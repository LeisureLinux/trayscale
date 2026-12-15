Trayscale
=========

[![Go Report Card](https://goreportcard.com/badge/deedles.dev/trayscale)](https://goreportcard.com/report/deedles.dev/trayscale) [![Build Debian 13 (.deb)](https://github.com/LeisureLinux/trayscale/actions/workflows/deb.yml/badge.svg?branch=debian13)](https://github.com/LeisureLinux/trayscale/actions/workflows/deb.yml)

## Why fork?

This is a personal fork of [DeedleFake/trayscale](https://github.com/DeedleFake/trayscale) that builds and runs on **Debian 13 (trixie)** with modern `tailscaled`. Upstream no longer does out of the box here:

| Problem | Detail |
|---|---|
| libadwaita too old | Upstream v0.19.0+ uses `AdwViewSwitcherSidebar` (libadwaita **>= 1.9**); Debian 13 ships **1.7.6**, so v0.21.0 panics on launch. |
| IPN bus API mismatch | Upstream v0.18.9 works with libadwaita 1.6, but depends on `tailscale.com v1.96.5` and subscribes with `NotifyInitialNetMap`/`NotifyRateLimit`, which `tailscaled 1.106.x` rejects with 400. |

The `debian13` branch keeps the **v0.18.9 UI** (libadwaita >= 1.6 compatible) but replaces `internal/tsutil/` with the **v0.21.0** implementation and bumps `tailscale.com` to **v1.106.5**, so both constraints are satisfied. See the branch diff for the exact patch. No changes are pushed upstream.

A GitHub Actions workflow (`.github/workflows/deb.yml`) builds an **amd64 .deb for Debian 13** from this branch and attaches it to tagged releases. Download the .deb from Releases or run the workflow manually (`workflow_dispatch`).

### Sibling project: TailRemote (remote desktop)

This fork is part of a small set of Debian 13 desktop tools maintained under the same account. If you also need **remote control of a machine** (rather than a tailnet status GUI), take a look at [LeisureLinux/tailremote](https://github.com/LeisureLinux/tailremote) — a ~0.5 MB native remote-desktop host that streams your desktop to any browser over Tailscale/Headscale or LAN via P2P WebRTC (no account, no viewer app, no relay). Its `niri` branch adds niri support on Debian 13 and ships an amd64 `.deb` too.

Trayscale answers "what is on my tailnet and how is it connected"; TailRemote answers "let me see and drive that machine's desktop". They complement each other and share the same "native, small, system libraries, no bundled GUI stack" approach on Debian 13.

Trayscale is an unofficial GUI interface for the Tailscale daemon particularly for use on Linux, as no official Linux GUI client exists. It provides a basic system tray icon and a fairly comprehensive UI with support for many of Tailscale's features.

_Disclaimer: This project is in a beta state. There may still be undiscovered bugs or compatibility issues. Use at your own risk._

![screenshot](https://github.com/user-attachments/assets/4f66b16d-0d6c-4dde-86d3-ecc9af6ea05e)

Tailscale Config
----------------

Trayscale interfaces with the Tailscale daemon, `tailscaled`, to perform many of its operations. In order for this to work, the daemon must have been configured with the current user as the "operator". To do this, run `sudo tailscale set --operator=$USER` from the command-line at least once manually.

Installation
------------

<a href='https://flathub.org/apps/details/dev.deedles.Trayscale'><img width='240' alt='Download on Flathub' src='https://flathub.org/assets/badges/flathub-badge-en.svg'/></a>

Note that the above config note about the current user being designated as an "operator" still applies to the Flatpak version of this app. However, the `tailscale` client is bundled into the Flatpak and thus does _not_ need to be in your `$PATH`.

### AUR

If you are on Arch Linux or a derivative, [Trayscale is available from the AUR](https://aur.archlinux.org/packages/trayscale).

### Manual

First, make sure that you have dependencies installed:

* Go >= 1.24
* GTK >= 4.0
* Libadwaita >= 1.6

The main Trayscale binary can be installed with `go install`:

```bash
$ go install deedles.dev/trayscale/cmd/trayscale@latest
```

If you would like, you can also copy the `.desktop` file, the icon, and other pieces of extra metadata into the places that they need to be put to function properly:

* `dev.deedles-trayscale.desktop` -> `$HOME/.local/share/applications/`
* `dev.deedles.Trayscale.png` -> `$HOME/.local/share/icons/hicolor/256x256/apps/`

Note that without copying both of these files into the correct locations, notifications will likely not function correctly in GNOME. Also keep in mind that if the `trayscale` binary is not in your `$PATH` in a way that the desktop environment can locate then the `.desktop` file will not be considered valid. If this is an issue, modify the file manually and change the `Exec=` line to point directly to the binary with an absolute path.

### macOS

First of all, please note that macOS support is not maintained or tested by the primary developer of Trayscale. Also note that the tray icon will _not_ work in macOS.

The simplest way to install Trayscale on macOS is via [Nixpkgs' unstable channel](https://search.nixos.org/packages?channel=unstable&query=trayscale). Note that it will need to be built from source if a binary cache is unavailable and the build can take some time.

To build it locally without Nix, first make sure that you have installed the Go compiler, as well as necessary dependencies. The dependencies are available as the following Homebrew packages:
* `libadwaita`
* `gtk4`
* `gobject-introspection`
* `harfbuzz`

Then, run the following in the root of the repository:

```
$ ./dist.sh build
$ ./dist.sh install-macos
```

Donate
------

<a href="https://www.buymeacoffee.com/DeedleFake" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-green.png" alt="Buy Me A Coffee" style="height: 60px !important;width: 217px !important;" ></a>
