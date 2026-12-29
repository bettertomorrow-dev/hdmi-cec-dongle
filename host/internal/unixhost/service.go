//go:build darwin || linux

// Package unixhost connects per-user service managers to the shared controller.
package unixhost

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"hdmi-cec-host/internal/core"
)

type service struct {
	path, data  string
	start, stop [][]string
}

func Configure(install bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	s := definition(home, exe)
	if install {
		if err = os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
			return err
		}
		file, err := os.OpenFile(s.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return fmt.Errorf("create service (uninstall any previous registration first): %w", err)
		}
		_, err = file.WriteString(s.data)
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			os.Remove(s.path)
			return fmt.Errorf("write %s: %w", s.path, errors.Join(err, closeErr))
		}
		if err := commands(s.start); err != nil {
			// A failed bootstrap must not leave a job that runs at next login.
			return errors.Join(err, os.Remove(s.path), reload())
		}
		return nil
	}
	if err = commands(s.stop); err != nil {
		return err
	}
	if err = os.Remove(s.path); err != nil {
		return err
	}
	return reload()
}

func commands(steps [][]string) error {
	for _, step := range steps {
		cmd := exec.Command(step[0], step[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", cmd, err)
		}
	}
	return nil
}

func Run(ctx context.Context, c *core.Controller) error {
	return watch(ctx, func(event core.PowerEvent) {
		eventCtx := ctx
		if event == core.Sleep || event == core.Shutdown {
			var cancel context.CancelFunc
			eventCtx, cancel = context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
		}
		if err := c.HandlePowerEvent(eventCtx, event, "user service"); err != nil {
			log.Printf("%s: %v", event, err)
		}
	})
}
