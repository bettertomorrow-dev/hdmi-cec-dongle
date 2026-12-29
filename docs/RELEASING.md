# Releasing HDMI-CEC Dongle

[VERSION](../VERSION) sets all three host versions and the firmware version prefix.
The firmware appends a source hash. See [build inputs](../references/README.md).

The [workflow](../.github/workflows/release-hdmi-cec.yml) builds and tests all three hosts and firmware
on pull requests, pushes to master and pushes of tags matching `hdmi-cec-v*`.
Only the release job can publish. It runs on tag pushes after validation and packaging.

1. Choose a version higher than every published release. Update `VERSION` to `X.Y.Z`.
2. If the USB protocol changed, update `checkVersion` in [serial.go](../host/internal/device/serial.go).
3. Run the [firmware checks](../README.md#firmware) and the host checks.

   ```sh
   (cd host && go test ./... && GOOS=windows go vet ./...)
   ```

4. Merge the reviewed change. Check the master run and download its `release` artifact.
5. Extract it and run `shasum -a 256 -c SHA256SUMS` inside the extracted directory.
   Expect `hdmi-cec.exe`, `hdmi-cec-darwin-arm64`, `hdmi-cec-linux-amd64`, `pico-cec.uf2`, `pico-cec.elf` and `manifest.json` to pass.

**Pushing the tag publishes to installed Windows services.** From a clean checkout of the tested
master commit, push only the new tag.

```sh
tag="hdmi-cec-v$(cat VERSION)"
git tag "$tag" HEAD && git push origin "refs/tags/$tag"
```

Check the tag run and all seven assets on [Releases](https://github.com/bettertomorrow-dev/hdmi-cec-dongle/releases).
Retry transient failures on the same commit. Check for an existing release before retrying publication.
For source fixes, use a new version. Never move a published tag.

The [installer](../install.ps1) changes as soon as master changes.
See [migration](WINDOWS_SERVICE.md#installation) for older hosts.
Update boards separately using the [flashing guide](FLASHING.md).
