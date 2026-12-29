package unixhost

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"hdmi-cec-host/internal/core"
)

const unit = "hdmi-cec.service"

func systemctl(args ...string) []string { return append([]string{"systemctl", "--user"}, args...) }
func reload() error                     { return commands([][]string{systemctl("daemon-reload")}) }

func definition(home, exe string) service {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(home, ".config")
	}
	path := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "%", "%%", "$", "$$", "\n", "\\n", "\r", "\\r").Replace(exe)
	return service{filepath.Join(dir, "systemd/user", unit), fmt.Sprintf(`[Unit]
Description=HDMI-CEC Dongle

[Service]
ExecStart="%s" service
Restart=on-failure
RestartSec=10

[Install]
WantedBy=default.target
`, path), [][]string{systemctl("daemon-reload"), systemctl("enable", "--now", unit)}, [][]string{systemctl("disable", "--now", unit)}}
}

const manager = "org.freedesktop.login1.Manager"
const busName = "org.freedesktop.login1"
const objectPath = "/org/freedesktop/login1"

func powerSignal(s *dbus.Signal) (core.PowerEvent, bool) {
	if len(s.Body) != 1 {
		return "", false
	}
	preparing, ok := s.Body[0].(bool)
	if !ok {
		return "", false
	}
	switch s.Name {
	case manager + ".PrepareForSleep":
		if preparing {
			return core.Sleep, true
		}
		return core.Wake, true
	case manager + ".PrepareForShutdown":
		if preparing {
			return core.Shutdown, true
		}
		return "", true // Cancelled shutdown. Reacquire the delay lock.
	}
	return "", false
}

func watch(ctx context.Context, emit func(core.PowerEvent)) error {
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		return fmt.Errorf("connect to system bus: %w", err)
	}
	defer bus.Close()
	signals := make(chan *dbus.Signal, 8)
	bus.Signal(signals)
	defer bus.RemoveSignal(signals)
	for _, member := range []string{"PrepareForSleep", "PrepareForShutdown"} {
		if err := bus.AddMatchSignal(dbus.WithMatchSender(busName), dbus.WithMatchObjectPath(objectPath), dbus.WithMatchInterface(manager), dbus.WithMatchMember(member)); err != nil {
			return err
		}
	}
	// logind waits for this descriptor to close before suspending, up to its policy limit.
	acquire := func() *os.File {
		request, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		var fd dbus.UnixFD
		err := bus.Object(busName, objectPath).CallWithContext(request, manager+".Inhibit", 0, "sleep:shutdown", "hdmi-cec", "Send TV standby", "delay").Store(&fd)
		if err != nil {
			log.Printf("logind delay unavailable, standby is best effort: %v", err)
			return nil
		}
		return os.NewFile(uintptr(fd), "logind delay")
	}
	lock := acquire()
	defer func() {
		if lock != nil {
			lock.Close()
		}
	}()
	emit(core.Startup)
	for {
		select {
		case <-ctx.Done():
			return nil
		case s, ok := <-signals:
			if !ok {
				return fmt.Errorf("system bus disconnected")
			}
			event, valid := powerSignal(s)
			if !valid {
				continue
			}
			if event != "" {
				emit(event)
			}
			if lock != nil {
				lock.Close()
				lock = nil
			}
			if event == core.Wake || event == "" {
				lock = acquire()
			}
		}
	}
}
