# macOS and Linux user services

Both services run as the signed-in user. The same executable provides the CLI, setup screens and service.
Use one account per dongle. Do not run these commands with sudo.

## Choose a binary

Download the matching binary and `SHA256SUMS` from the same
[release](https://github.com/bettertomorrow-dev/hdmi-cec-dongle/releases).
Releases through 0.9.0 contain only the Windows host. For an unreleased build, see below.

| System | Binary | Manager |
| --- | --- | --- |
| macOS on Apple Silicon | hdmi-cec-darwin-arm64 | launchd GUI LaunchAgent |
| Linux x86-64 | hdmi-cec-linux-amd64 | systemd user unit and systemd-logind |

On macOS, use a graphical login. Release builds have no Developer ID signature or notarization.
If macOS blocks execution, review the source and build locally.

```sh
mkdir -p "$HOME/.local/bin"
grep '  hdmi-cec-darwin-arm64$' SHA256SUMS | shasum -a 256 -c - &&
  install -m 755 hdmi-cec-darwin-arm64 "$HOME/.local/bin/hdmi-cec"
```

On Linux, use a session with a systemd user manager and system bus.
Check that your user can read and write the dongle's serial device, usually `/dev/ttyACM*`.
If access fails, check the device's owning group and your distribution's serial access rules.

```sh
grep '  hdmi-cec-linux-amd64$' SHA256SUMS | sha256sum -c - &&
  install -Dm755 hdmi-cec-linux-amd64 "$HOME/.local/bin/hdmi-cec"
```

### Build from source instead

Use the Go version in [go.mod](../host/go.mod). macOS requires Xcode Command Line Tools and cgo.
From the repository root, run:

```sh
mkdir -p "$HOME/.local/bin"
(cd host && go build -trimpath -ldflags "-X main.version=$(cat ../VERSION)" -o "$HOME/.local/bin/hdmi-cec" ./cmd/hdmi-cec)
```

## Register and configure

**Installation starts the service immediately.** Startup defaults to on and can wake the TV.
Every service start, including a restart, counts as Startup. To change the defaults first,
run `hdmi-cec setup --dry-run` with the same account. It saves real settings using a simulated adapter.

```sh
export PATH="$HOME/.local/bin:$PATH"
hdmi-cec install
hdmi-cec status
hdmi-cec setup
```

Choose the PC's video input. Automatic detection switches the TV between inputs.
Use `hdmi-cec on`, `hdmi-cec input HDMI2` or `hdmi-cec off` for manual control.
The serial port opens on demand. Status can show disconnected before the first command.

## Power events and diagnostics

Both services use the same event settings as Windows. Standby uses a three-second timeout.
The OS may suspend or terminate the session before the adapter responds.
A normal service stop sends no standby command.

### macOS

The LaunchAgent loads at GUI login. It uses NSWorkspace sleep and wake notifications.
Apple's [power-off notification](https://developer.apple.com/documentation/appkit/nsworkspace/willpoweroffnotification)
also covers logout. Disable Shutdown in setup if logging out should leave the TV on.

- Registration: `~/Library/LaunchAgents/dev.bettertomorrow.hdmi-cec.plist`
- Settings: `~/Library/Application Support/HdmiCecHost/config.json`
- Status: `launchctl print "gui/$(id -u)/dev.bettertomorrow.hdmi-cec"`

### Linux

The unit starts with the user's default target. It receives PrepareForSleep and PrepareForShutdown
from logind. It requests a [delay inhibitor](https://systemd.io/INHIBITOR_LOCKS/) for standby.
If policy denies the delay, the service still handles notifications. Logout alone does not count as shutdown.

- Registration: `~/.config/systemd/user/hdmi-cec.service`
- Settings: `~/.config/HdmiCecHost/config.json`
- Status: `systemctl --user status hdmi-cec.service`
- Logs: `journalctl --user -u hdmi-cec.service`

If you set XDG_CONFIG_HOME, use the same value in the shell and user manager.

## Remove or update

Run `hdmi-cec uninstall` to stop the service and remove its registration.
This keeps the binary and settings. For updates, uninstall before replacing the binary.
Verify and install the new binary, then run `hdmi-cec install` again.
Only the Windows service supports automatic updates.

## Test without registration

Stop any existing host first. Both modes use `~/.hdmi-cec/host.sock`.
Run `hdmi-cec service --dry-run` to observe real OS events with a simulated adapter.
Use `hdmi-cec status` in another terminal. Press Ctrl+C to exit.
For a terminal host without OS events, run `hdmi-cec run --dry-run`.
