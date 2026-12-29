# Wiring the standalone HDMI-CEC adapter

The PC sends video directly to the TV. A second HDMI port carries CEC commands from the dongle.
USB connects the XIAO to the PC for both power and serial data.

**Prototype status.** The [0.7.0 test](VALIDATION.md) confirmed USB communication.
A transmission from macOS reported a collision. The cause remains unknown.
An earlier firmware woke the TV, but that test did not verify this host-driven setup.

## Parts and tools

- Seeed Studio XIAO RP2350 and a USB-C data cable
- HDMI Type A male breakout with numbered contacts and two insulated wires
- Separate HDMI cable for the PC and a spare HDMI input on the TV
- Multimeter, insulation and strain relief
- Soldering iron and solder for bare pads

## Assembly

Disconnect USB and HDMI before soldering or checking continuity.
Use the breakout's pin diagram. The solder side mirrors the mating face.
[config.cmake](../config.cmake) selects GPIO3.

| Signal | HDMI pin | XIAO | GPIO |
| --- | --- | --- | --- |
| CEC | 13 | D10 | 3 |
| DDC/CEC Ground | 17 | GND | — |

1. Connect the two wires according to the table. Leave every other HDMI contact open.
2. Check continuity end to end. Check for shorts between wires and to adjacent pins.
3. Insulate exposed joints and secure the wires so cable movement cannot pull on the pads.
4. [Flash the board](FLASHING.md) with HDMI disconnected.

## Electrical checks

Never connect HDMI +5 V (pin 18) to USB power or GPIO. Leave DDC (15/16) and video disconnected.
CEC is a shared open-drain bus. Never drive it high or add a 5 V pull-up.
The [driver](../firmware/src/cec-frame.c) drives low and switches to input to release the line.
It disables internal pulls by default and relies on the existing bus pull-up.

Before connecting GPIO3, measure idle CEC voltage relative to pin 17 on the TV breakout.
Compare it with the RP2350 datasheet limits for your board revision and power state.
If the voltage is incompatible or you cannot verify safe operation with USB off,
use a CEC interface with powered-off isolation before connecting the GPIO.

Enable CEC on the TV. Check that the bus returns high and other devices still work.
Disconnect the dongle if the line stays low or other devices stop responding.
See [diagnostics](DIAGNOSTICS.md) before retrying.

In Windows setup, select the PC's video port. For example, with video on HDMI2 and the
dongle on HDMI4, choose HDMI2. The host supplies the physical address without reading EDID.

## Actual build

| Parameter | Value |
| --- | --- |
| Board | Seeed Studio XIAO RP2350 |
| Board / chip revision | Not recorded yet |
| TV model and CEC settings | Not recorded yet |
| Adapter's HDMI port | Not recorded yet |
| USB power source | To be confirmed during testing |
| USB really powers off between boots | To be checked |
| Soldering and idle line level | To be checked |

Use the PC's USB data port. A TV USB port or a charger alone cannot carry host commands.

## Sources

- [pico-cec: hardware](https://github.com/gkoh/pico-cec#hardware).
- [Seeed: XIAO RP2350](https://wiki.seeedstudio.com/xiao_rp2350_arduino/).
- [RP2350 datasheet](https://datasheets.raspberrypi.com/rp2350/rp2350-datasheet.pdf).
