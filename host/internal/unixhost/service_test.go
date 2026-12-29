//go:build linux || darwin

package unixhost

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRegistration(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("PATH", home)
	for _, tool := range []string{"systemctl", "launchctl"} {
		if err := os.WriteFile(filepath.Join(home, tool), []byte("#!/bin/sh\necho \"$@\" >> \"$HOME/calls\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s := definition(home, exe)
	if !strings.HasPrefix(s.path, home+"/") {
		t.Fatal(s.path)
	}
	if err := Configure(true); err != nil {
		t.Fatal(err)
	}
	if err := Configure(true); err == nil {
		t.Fatal("overwrote existing service")
	}
	data, err := os.ReadFile(s.path)
	if err != nil || !strings.Contains(string(data), "service") {
		t.Fatalf("%s: %v", data, err)
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("/usr/bin/plutil", "-lint", s.path).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	if err := Configure(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.path); !os.IsNotExist(err) {
		t.Fatal("registration still exists")
	}
	calls, err := os.ReadFile(filepath.Join(home, "calls"))
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"bootstrap gui/", "bootout gui/"}
	if runtime.GOOS == "linux" {
		expected = []string{"--user daemon-reload", "--user enable --now hdmi-cec.service", "--user disable --now hdmi-cec.service"}
	}
	for _, line := range expected {
		if !strings.Contains(string(calls), line) {
			t.Errorf("missing %q in %s", line, calls)
		}
	}
}

func TestFailedRegistrationRemovesFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home)
	if err := Configure(true); err == nil {
		t.Fatal("expected missing manager error")
	}
	if _, err := os.Stat(definition(home, "").path); !os.IsNotExist(err) {
		t.Fatal("failed install left a registration")
	}
}
