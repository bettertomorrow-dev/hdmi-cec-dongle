//go:build !windows

package ipc

import (
	"errors"
	"net"
	"os"
	"path/filepath"
)

// Service managers and interactive shells may have different temporary directories.
var Address = filepath.Join(os.Getenv("HOME"), ".hdmi-cec", "host.sock")

// Listen opens a private socket shared by the service and the user’s CLI.
func Listen(Access) (net.Listener, error) {
	if !filepath.IsAbs(Address) {
		return nil, errors.New("set HOME to an absolute path")
	}
	if err := os.MkdirAll(filepath.Dir(Address), 0700); err != nil {
		return nil, err
	}
	if conn, err := dial(); err == nil {
		conn.Close()
		return nil, errors.New("another host is already listening on " + Address)
	}
	if info, err := os.Lstat(Address); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return nil, errors.New("refusing to replace non-socket " + Address)
		}
		if err := os.Remove(Address); err != nil {
			return nil, err
		}
	}
	listener, err := net.Listen("unix", Address)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(Address, 0o600); err != nil {
		listener.Close()
		return nil, err
	}
	return listener, nil
}

func dial() (net.Conn, error) { return net.Dial("unix", Address) }
