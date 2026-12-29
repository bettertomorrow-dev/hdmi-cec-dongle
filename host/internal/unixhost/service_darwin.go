package unixhost

/*
#cgo LDFLAGS: -framework AppKit -framework Foundation
#include <stdint.h>
void observePower(uintptr_t handle);
*/
import "C"

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/cgo"
	"strings"

	"hdmi-cec-host/internal/core"
)

const label = "dev.bettertomorrow.hdmi-cec"

func definition(home, exe string) service {
	path := filepath.Join(home, "Library/LaunchAgents", label+".plist")
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	var escaped strings.Builder
	xml.EscapeText(&escaped, []byte(exe))
	return service{path, fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
 <key>Label</key><string>%s</string>
 <key>ProgramArguments</key><array><string>%s</string><string>service</string></array>
 <key>RunAtLoad</key><true/>
 <key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
</dict></plist>
`, label, escaped.String()), [][]string{{"launchctl", "bootstrap", domain, path}}, [][]string{{"launchctl", "bootout", domain + "/" + label}}}
}

func reload() error { return nil }

// AppKit must run on the original main thread.
func init() {
	if len(os.Args) > 1 && strings.EqualFold(os.Args[1], "service") {
		runtime.LockOSThread()
	}
}

type observer struct {
	ctx  context.Context
	emit func(core.PowerEvent)
}

func watch(ctx context.Context, emit func(core.PowerEvent)) error {
	handle := cgo.NewHandle(observer{ctx, emit})
	defer handle.Delete()
	C.observePower(C.uintptr_t(handle))
	return nil
}

//export powerEvent
func powerEvent(handle C.uintptr_t, event C.int) C.int {
	o := cgo.Handle(handle).Value().(observer)
	if o.ctx.Err() != nil {
		return 0
	}
	switch event {
	case 1:
		o.emit(core.Startup)
	case 2:
		o.emit(core.Sleep)
	case 3:
		o.emit(core.Wake)
	case 4:
		o.emit(core.Shutdown)
	}
	return 1
}
