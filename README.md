# deej

deej is an **open-source hardware volume mixer** for Windows and Linux PCs. It lets you use real-life sliders (like a DJ!) to **seamlessly control the volumes of different apps** (such as your music player, the game you're playing and your voice chat session) without having to stop what you're doing.

**Join the [deej Discord server](https://discord.gg/nf88NJu) if you need help or have any questions!**

[![Discord](https://img.shields.io/discord/702940502038937667?logo=discord)](https://discord.gg/nf88NJu)

> **_New:_** [work-in-progress deej FAQ](./docs/faq/faq.md)!

> **About this fork:** the [original deej project](https://github.com/omriharel/deej) is no longer maintained. This fork keeps it working on modern Linux desktops:
> - a self-contained [AppImage](#linux-appimage) with an install script (app menu entry + autostart)
> - no GTK/appindicator/webkit dependencies anymore - the tray icon talks to the desktop directly over D-Bus
> - `deej.current` (control the focused app) works on Linux with KDE Plasma (including Wayland)
> - clear notifications for serial port problems (missing port, no permission, port in use)
> - all dependencies updated to their latest versions

deej consists of a [lightweight desktop client](#features) written in Go, and an Arduino-based hardware setup that's simple and cheap to build. [**Check out some versions built by members of our community!**](./community.md)

**[Download the latest upstream release (Windows)](https://github.com/omriharel/deej/releases/latest) | [Linux: build the AppImage](#linux-appimage) | [Video demonstration](https://youtu.be/VoByJ4USMr8) | [Build video by Tech Always](https://youtu.be/x2yXbFiiAeI)**

![deej](assets/build-3d-annotated.png)

> _**Psst!** [No 3D printer? No problem!](./assets/build-shoebox.jpg)_ You can build deej on some cardboard, a shoebox or even a breadboard :)

## Table of contents

- [Features](#features)
- [How it works](#how-it-works)
  - [Hardware](#hardware)
    - [Schematic](#schematic)
  - [Software](#software)
- [Slider mapping (configuration)](#slider-mapping-configuration)
- [Build your own!](#build-your-own)
  - [FAQ](#faq)
  - [Build video](#build-video)
  - [Bill of Materials](#bill-of-materials)
  - [Thingiverse collection](#thingiverse-collection)
  - [Build procedure](#build-procedure)
- [How to run](#how-to-run)
  - [Requirements](#requirements)
  - [Download and installation](#download-and-installation)
  - [Linux (AppImage)](#linux-appimage)
  - [Building from source](#building-from-source)
- [Community](#community)
- [License](#license)

## Features

deej is written in Go and [distributed](https://github.com/omriharel/deej/releases/latest) as a portable (no installer needed) executable.

- Bind apps to different sliders
  - Bind multiple apps per slider (i.e. one slider for all your games)
  - Bind the master channel
  - Bind "system sounds" (on Windows)
  - Bind specific audio devices by name (on Windows)
  - Bind currently active app (on Windows, and on Linux with KDE Plasma)
  - Bind all other unassigned apps
- Control your microphone's input level
- Lightweight desktop client, consuming around 10MB of memory
- Runs from your system tray
- Helpful notifications to let you know if something isn't working

> **Looking for the older Python version?** It's no longer maintained, but you can always find it in the [`legacy-python` branch](https://github.com/omriharel/deej/tree/legacy-python).

## How it works

### Hardware

- The sliders are connected to 5 (or as many as you like) analog pins on an Arduino Nano/Uno board. They're powered from the board's 5V output (see schematic)
- The board connects via a USB cable to the PC

#### Schematic

![Hardware schematic](assets/schematic.png)

### Software

- The code running on the Arduino board is a [C program](./arduino/deej-5-sliders-vanilla/deej-5-sliders-vanilla.ino) constantly writing current slider values over its serial interface
- The PC runs a lightweight [Go client](./pkg/deej/cmd/main.go) in the background. This client reads the serial stream and adjusts app volumes according to the given configuration file

## Slider mapping (configuration)

deej uses a simple YAML-formatted configuration file named [`config.yaml`](./config.yaml), placed alongside the deej executable (or rather, in deej's working directory). When using the [Linux AppImage](#linux-appimage), the config lives in `$XDG_CONFIG_HOME/deej/config.yaml` instead (normally `~/.config/deej/config.yaml`) - a default one is created on first launch.

The config file determines which applications (and devices) are mapped to which sliders, and which parameters to use for the connection to the Arduino board, as well as other user preferences.

**This file auto-reloads when its contents are changed, so you can change application mappings on-the-fly without restarting deej.**

It looks like this:

```yaml
slider_mapping:
  0: master
  1: chrome.exe
  2: spotify.exe
  3:
    - pathofexile_x64.exe
    - rocketleague.exe
  4: discord.exe

# set this to true if you want the controls inverted (i.e. top is 0%, bottom is 100%)
invert_sliders: false

# settings for connecting to the arduino board
com_port: COM4
baud_rate: 9600

# adjust the amount of signal noise reduction depending on your hardware quality
# supported values are "low" (excellent hardware), "default" (regular hardware) or "high" (bad, noisy hardware)
noise_reduction: default
```

- `master` is a special option to control the master volume of the system _(uses the default playback device)_
- `mic` is a special option to control your microphone's input level _(uses the default recording device)_
- `deej.unmapped` is a special option to control all apps that aren't bound to any slider ("everything else")
- `deej.current` is a special option to control whichever app is currently in focus. This works on Windows, and on Linux under KDE Plasma (including Wayland), where deej loads a small KWin script to learn which window is focused
- On Windows, you can specify a device's full name, i.e. `Speakers (Realtek High Definition Audio)`, to bind that device's level to a slider. This doesn't conflict with the default `master` and `mic` options, and works for both input and output devices.
  - Be sure to use the full device name, as seen in the menu that comes up when left-clicking the speaker icon in the tray menu
- `system` is a special option on Windows to control the "System sounds" volume in the Windows mixer
- All names are case-**in**sensitive, meaning both `chrome.exe` and `CHROME.exe` will work
- On Linux, app names have no `.exe` suffix and match the binary name of the app's audio stream (e.g. `firefox`, `zen`, `discord`). To find them, play some audio in the app and look for `application.process.binary` in the output of `pactl list sink-inputs`
- On Linux, `com_port` is a device path such as `/dev/ttyACM0` or `/dev/ttyUSB0`. Prefer the stable path under `/dev/serial/by-id/` (see `ls -l /dev/serial/by-id/`), since the `ttyACM` numbers can change when other USB serial devices are connected
- You can create groups of process names (using a list) to either:
    - control more than one app with a single slider
    - choose whichever process in the group that's currently running (i.e. to have one slider control any game you're playing)

## Build your own!

Building deej is very simple. You only need a few relatively cheap parts - it's an excellent starter project (and my first Arduino project, personally). Remember that if you need any help or have a question that's not answered here, you can always [join the deej Discord server](https://discord.gg/nf88NJu).

Build deej for yourself, or as an awesome gift for your gaming buddies!

### FAQ

I've started a highly focused effort of writing a proper FAQ page for deej, covering many basic and advanced topics.

It is still _very much a work-in-progress_, but I'm happy to [share it in its current state](./docs/faq/faq.md) in hopes that it at least covers some questions you might have.

FAQ feedback in our [community Discord](https://discord.gg/nf88NJu) is strongly encouraged :)

### Build video

In case you prefer watching to reading, Charles from the [**Tech Always**](https://www.youtube.com/c/TechAlways) YouTube channel has made [**a fantastic video**](https://youtu.be/x2yXbFiiAeI) that covers the basics of building deej for yourself, including parts, costs, assembly and software. I highly recommend checking it out!

### Bill of Materials

- An Arduino Nano, Pro Micro or Uno board
  - I officially recommend using a Nano or a Pro Micro for their smaller form-factor, friendlier USB connectors and more analog pins. Plus they're cheaper
  - You can also use any other development board that has a Serial over USB interface
- A few slider potentiometers, up to your number of free analog pins (the cheaper ones cost around 1-2 USD each, and come with a standard 10K Ohm variable resistor. These _should_ work just fine for this project)
  - **Important:** make sure to get **linear** sliders, not logarithmic ones! Check the product description
  - You can also use circular knobs if you like
- Some wires
- Any kind of box to hold everything together. **You don't need a 3D printer for this project!** It works fantastically with just a piece of cardboard or a shoebox. That being said, if you do have one, read on...

### Thingiverse collection

With many different 3D-printed designs being added to our [community showcase](./community.md), it felt right to gather all of them in a Thingiverse collection for you to browse. If you have access to a 3D printer, feel free to use one of the designs in your build.

**[Visit our community-created design collection on Thingiverse!](https://thingiverse.com/omriharel/collections/deej)**

> You can also [submit your own](https://discord.gg/nf88NJu) design to be added to the collection. Regardless, if you do upload your design to Thingiverse, _please add a `deej` tag to it so that others can find it more easily_.


### Build procedure

- Connect everything according to the [schematic](#schematic)
- Test with a multimeter to be sure your sliders are hooked up correctly
- Flash the Arduino chip with the sketch in [`arduino\deej-5-sliders-vanilla`](./arduino/deej-5-sliders-vanilla/deej-5-sliders-vanilla.ino)
  - _Important:_ If you have more or less than 5 sliders, you must edit the sketch to match what you have
- After flashing, check the serial monitor. You should see a constant stream of values separated by a pipe (`|`) character, e.g. `0|240|1023|0|483`
  - When you move a slider, its corresponding value should move between 0 and 1023
- Congratulations, you're now ready to run the deej executable!

## How to run

### Requirements

#### Windows

- Windows. That's it

#### Linux

- No extra libraries are needed. Build the [AppImage](#linux-appimage) (or a plain binary, see [building from source](#building-from-source))
- PulseAudio or PipeWire (with `pipewire-pulse`, the default on most current distros)
- A desktop with StatusNotifierItem tray support for the tray icon (e.g. KDE Plasma; GNOME needs the [AppIndicator extension](https://extensions.gnome.org/extension/615/appindicator-support/))
- Permission to access the Arduino's serial port. The device usually belongs to the `uucp` group (Arch-based distros) or `dialout` group (Debian/Ubuntu/Fedora) - check with `ls -lL /dev/ttyACM0`. Either add yourself to that group and log out and back in:

  ```sh
  sudo usermod -aG uucp $USER    # or: dialout
  ```

  or grant access to the active desktop user with a udev rule, which takes effect without logging out. Replace the vendor/product IDs with your board's (see `lsusb`; `2341:8036` is an Arduino Leonardo). The file name must sort before `73-seat-late.rules`, otherwise the `uaccess` tag has no effect:

  ```sh
  echo 'SUBSYSTEM=="tty", ATTRS{idVendor}=="2341", ATTRS{idProduct}=="8036", TAG+="uaccess"' | sudo tee /etc/udev/rules.d/70-deej-arduino.rules
  sudo udevadm control --reload && sudo udevadm trigger
  ```

- `deej.current` requires KDE Plasma (tested on Plasma 6); on other desktops it's ignored

### Download and installation

- On Windows, head over to the original project's [releases page](https://github.com/omriharel/deej/releases) and download the [latest version](https://github.com/omriharel/deej/releases/latest)'s executable and configuration file (`deej.exe` and `config.yaml`). Note that these are upstream builds, without this fork's changes - this fork doesn't publish releases yet
- Place them in the same directory anywhere on your machine
- (Optional, on Windows) Create a shortcut to `deej.exe` and copy it to `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup` to have deej run on boot
- On Linux, there are no pre-built releases - build the [AppImage](#linux-appimage) yourself, it only takes a minute

### Linux (AppImage)

The AppImage is a single self-contained file: it bundles a static deej binary and runs on any x86_64 distro without installing dependencies.

**Prerequisites:** [Go](https://go.dev/dl/) 1.26 or newer, `git`, and [appimagetool](https://github.com/AppImage/appimagetool/releases) (in your `PATH`, or pointed to by `APPIMAGETOOL=/path/to/appimagetool`).

**Build** (clone the repository, then build from its root):

```sh
git clone https://github.com/MarcoKnabe/deej_MKedit.git deej
cd deej
pkg/deej/scripts/linux/build-appimage.sh
```

If you already have a checkout, skip the first two lines and run the build script from its root. This creates `deej-x86_64.AppImage` in the repository root. You can run it directly - it uses `$XDG_CONFIG_HOME/deej/` (normally `~/.config/deej/`) for `config.yaml` and its `logs/` (override with the `DEEJ_CONFIG_DIR` environment variable) and creates a default config on first launch. Edit that config to map your sliders and set `com_port`.

**Install** (optional, recommended):

```sh
pkg/deej/scripts/linux/install-appimage.sh
```

This copies the AppImage to `~/Applications/deej.AppImage` (override with `DEEJ_INSTALL_DIR`), adds deej to your app menu, and **starts deej automatically when you log in** (an XDG autostart entry in `$XDG_CONFIG_HOME/autostart/deej.desktop`, normally `~/.config/autostart/deej.desktop`). After rebuilding, re-run the install script to update the installed copy.

Autostart is enabled on the first install. Later runs keep your choice: if you disabled or removed deej in your desktop's autostart settings, it stays that way. To change it from the command line, pass `--autostart` to enable it or `--no-autostart` to disable it.

**Troubleshooting:** deej writes a log to `$XDG_CONFIG_HOME/deej/logs/deej-latest-run.log` (normally `~/.config/deej/logs/`). If the serial port is missing, not accessible, or in use by another program, deej shows a notification explaining why and quits - see the serial port permission notes under [requirements](#linux). Other connection problems (e.g. `com_port` pointing at a device that isn't a serial port) don't show a notification: deej keeps running in the tray, but the sliders do nothing - check the log for `Failed to open serial connection`.

### Building from source

If you'd rather not download a compiled executable, or want to extend deej or modify it to your needs, feel free to clone the repository and build it yourself. All you need is a Go 1.26 (or above) environment on your machine. If you go this route, make sure to check out the [developer scripts](./pkg/deej/scripts):

- `pkg/deej/scripts/linux/build-dev.sh` / `build-release.sh` build a plain `deej-dev` / `deej-release` binary. It reads `config.yaml` from the directory you start it in
- `pkg/deej/scripts/linux/build-appimage.sh` and `install-appimage.sh` build and install the [AppImage](#linux-appimage)
- On Linux, deej is pure Go, so it builds with `CGO_ENABLED=0` and needs no C libraries or headers

> Windows builds haven't been tested in this fork yet.

To build a plain binary from a fresh clone:

```sh
git clone https://github.com/MarcoKnabe/deej_MKedit.git deej
cd deej
pkg/deej/scripts/linux/build-release.sh
```

Please note that the package code resides in the `pkg/deej` directory, and its Go module path is still `github.com/omriharel/deej` (unchanged from the original project).

If you need any help with this, please [join our Discord server](https://discord.gg/nf88NJu).

## Community

[![Discord](https://img.shields.io/discord/702940502038937667?logo=discord)](https://discord.gg/nf88NJu)

deej is a relatively new project, but a vibrant and awesome community is rapidly growing around it. Come hang out with us in the [deej Discord server](https://discord.gg/nf88NJu), or check out a whole bunch of cool and creative builds made by our members in the [community showcase](./community.md).

The server is also a great place to ask questions, suggest features or report bugs (but of course, feel free to use GitHub if you prefer).

### Donations

If you love deej and want to show your support for this project, you can do so using the link below. Please don't feel obligated to donate - building the project and telling your friends about it goes a very long way! Thank you very much.

[![ko-fi](https://www.ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/omriharel)

### Contributing

Please see [`docs/CONTRIBUTING.md`](./docs/CONTRIBUTING.md).

## License

deej is released under the [MIT license](./LICENSE).
