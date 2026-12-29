# HDMI-CEC Dongle

![HDMI-CEC Dongle, a DIY HDMI adapter for Windows, Linux and macOS.](docs/assets/hdmi-cec-dongle-header.png)

A Seeed Studio XIAO RP2350 adapter executes CEC commands for a Windows, macOS or Linux host. After power-up
or reset the firmware sends nothing on the CEC bus: the TV turns on only when the host requests it.

The [firmware](firmware/README.md) handles the bus. The [Go service and CLI](host/)
control TV power and select the PC's video input.

**Hardware status.** The recorded 0.7.0 test verified USB commands but reported a CEC collision.
See [validation results](docs/VALIDATION.md) before building.

## Wiring

| HDMI Type A | XIAO RP2350 |
| --- | --- |
| pin 13, CEC | D10 / GPIO3 |
| pin 17, DDC/CEC GND | GND |

Power comes from USB-C. HDMI +5 V, DDC and the video lines are not connected to the XIAO. The
PC sends video over a separate HDMI cable. Details: [docs/HARDWARE.md](docs/HARDWARE.md).

1. [Assemble and check the adapter](docs/HARDWARE.md) with HDMI disconnected.
2. [Flash the UF2](docs/FLASHING.md#5-manual-uf2-copy) from a [release](https://github.com/bettertomorrow-dev/hdmi-cec-dongle/releases).
3. Enable CEC on the TV. Connect the dongle to a spare HDMI port and the PC over USB.
4. [Install the host](#host-services). Choose the PC's video port in setup.

## Firmware

On Apple Silicon macOS with Homebrew and Python 3.12+, run from the repository root (the tooling lives in
[.agents/skills/_shared/](.agents/skills/_shared/cec.py) and re-runs itself inside
`.venv` once `setup` has created it):

```sh
python3 .agents/skills/_shared/cec.py setup
python3 .agents/skills/_shared/cec.py doctor
python3 .agents/skills/_shared/cec.py build
.venv/bin/python tests/run.py
```

Image: `build/host-rp2350/pico-cec.uf2`. Flashing and recovery:
[docs/FLASHING.md](docs/FLASHING.md). USB console commands and CEC line diagnostics:
[docs/DIAGNOSTICS.md](docs/DIAGNOSTICS.md).

USB protocol:

```text
cec submit 1 raw 4004      # Image View On -> TV
cec submit 2 raw 4f822000  # Active Source (hex frame of 1..16 bytes, sender 4x)
cec status 2
```

Machine responses start with `@cec`. One command runs at a time. The firmware never retries
and never reads EDID: the host application builds the frame sequences.

## Host services

| Platform | Service | Release asset |
| --- | --- | --- |
| [Windows 10/11 x64](#windows-1011-x64) | Service Control Manager | `hdmi-cec.exe` |
| [macOS Apple Silicon](docs/UNIX_SERVICES.md#macos) | launchd LaunchAgent | `hdmi-cec-darwin-arm64` |
| [Linux x86-64](docs/UNIX_SERVICES.md#linux) | systemd user service | `hdmi-cec-linux-amd64` |

For macOS and Linux, follow the [installation and removal guide](docs/UNIX_SERVICES.md).
These services start in a user session. Releases through 0.9.0 only include the Windows host.

## Windows 10/11 x64

Install or update with one command in PowerShell (it asks for administrator rights):

```powershell
irm https://raw.githubusercontent.com/bettertomorrow-dev/hdmi-cec-dongle/master/install.ps1 | iex
```

[install.ps1](install.ps1) downloads `hdmi-cec.exe` from the
[latest hdmi-cec release](https://github.com/bettertomorrow-dev/hdmi-cec-dongle/releases),
checks it against `SHA256SUMS`, installs it to `%ProgramFiles%\HdmiCecHost` (added to `PATH`),
starts the `HdmiCecHost` service and, on a first install, opens the setup:

```text
HDMI-CEC Setup

Video input: < 2 >

Turn TV on:
[x] Wake
[x] Startup

Turn TV off:
[x] Sleep
[x] Shutdown

Save   Cancel
```

Without a saved input the setup first asks for the TV input number, or detects it by
switching the TV through HDMI1…HDMI4. Open it again any time with `hdmi-cec setup`.

User commands: `setup`, `on`, `off`, `input HDMI1`…`HDMI4`, `input 2.1.0.0`, `status`,
`update` (`--force` reinstalls the latest release), `version`. Full installation and diagnostics guide:
[docs/WINDOWS_SERVICE.md](docs/WINDOWS_SERVICE.md).

The service turns the TV on when Windows starts or wakes from sleep, selects the saved input
five seconds later, and puts the TV into standby when Windows sleeps or shuts down; each
event can be switched off in the setup. A manual start or a service restart does not turn the
TV on.

The configuration lives in `%ProgramData%\HdmiCecHost\config.json`. The service updates
itself from GitHub Releases once a day; see
[docs/WINDOWS_SERVICE.md](docs/WINDOWS_SERVICE.md#updates).

## Development and dry run

The host builds and runs on macOS and Linux too. `--dry-run` replaces the adapter with a
simulation that logs every CEC frame, so the CLI, the setup screens and the host logic can be
tried on any machine:

```sh
cd host
go test ./...
go run ./cmd/hdmi-cec setup --dry-run   # setup screens against a local config, no host needed
go run ./cmd/hdmi-cec run --dry-run     # host in this terminal; in another one:
go run ./cmd/hdmi-cec setup             #   setup, on, off, input HDMI2, status, …
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-X main.version=$(cat ../VERSION)" -o ../build/windows-amd64/hdmi-cec.exe ./cmd/hdmi-cec
```

Windows uses a named pipe. macOS and Linux use `~/.hdmi-cec/host.sock`.

## Releases

[docs/RELEASING.md](docs/RELEASING.md).
