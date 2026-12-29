package unixhost

import (
	"github.com/godbus/dbus/v5"
	"hdmi-cec-host/internal/core"
	"testing"
)

func TestPowerSignal(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		event core.PowerEvent
		valid bool
	}{
		{"PrepareForSleep", true, core.Sleep, true},
		{"PrepareForSleep", false, core.Wake, true},
		{"PrepareForShutdown", true, core.Shutdown, true},
		{"PrepareForShutdown", false, "", true},
		{"PrepareForSleep", "true", "", false},
		{"Other", true, "", false},
	} {
		event, ok := powerSignal(&dbus.Signal{Name: manager + "." + tc.name, Body: []any{tc.value}})
		if event != tc.event || ok != tc.valid {
			t.Errorf("%+v: %q, %t", tc, event, ok)
		}
	}
}
