# HDMI-CEC Dongle

See [README.md](README.md) for assembly and installation.

## Layout

- `firmware/`: a fork of [gkoh/pico-cec](https://github.com/gkoh/pico-cec). Keep its
  `LICENSE` and the contributor list in `firmware/README.md`. `pico-sdk`, `FreeRTOS-Kernel` and
  `tcli` are submodules pinned to the commits recorded in git.
- `host/`: Go host. All three platforms share
  `internal/core` (CEC sequences, config, power events), `internal/ipc` (requests; named pipe
  on Windows, Unix socket elsewhere), `internal/tui` (Bubble Tea setup screens; future
  interactive screens go here too). Keep Windows SCM in `internal/winhost` and
  launchd and systemd user services in `internal/unixhost`.
- `install.ps1`: one-command Windows installer, served from `master`.
- `VERSION`: the single version for the firmware, all host binaries and the release tag
  `hdmi-cec-vX.Y.Z`.
- `.agents/skills/`: agent skills. `_shared/cec.py` is the build, flash and console tool for
  every skill and for CI; new flashing or debugging tooling goes into `_shared/` or the owning
  skill's folder.

## Rules

- Write all documentation, comments, commit messages and user-facing strings in English.
- The firmware is passive: it transmits only frames the host submits, always from logical
  address 4. CEC sequences (on, input, standby) belong in `host/internal/core`.
- A change to the USB protocol updates the host's minimum firmware check
  (`checkVersion` in `host/internal/device/serial.go`) in the same change.
- The board and TV are real hardware: flash or transmit CEC frames when the user asked for it,
  and ask first otherwise.

## Checks

- `.venv/bin/python tests/run.py`: firmware unit tests and tooling tests.
- `cd host && go test ./... && GOOS=windows go vet ./...`
- Without the adapter: `go run ./cmd/hdmi-cec run --dry-run` hosts a simulated adapter that logs
  frames; `setup --dry-run` opens the setup screens on their own.
- The firmware compiles only through `python3 .agents/skills/_shared/cec.py build`.

## Docs

- Releasing: [docs/RELEASING.md](docs/RELEASING.md).
- Windows service and self-update: [docs/WINDOWS_SERVICE.md](docs/WINDOWS_SERVICE.md).
- Wiring: [docs/HARDWARE.md](docs/HARDWARE.md).
- macOS and Linux user services: [docs/UNIX_SERVICES.md](docs/UNIX_SERVICES.md).
