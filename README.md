<p align="center">
  <img src="assets/demo.gif" alt="Lumio Squish: a green blob falls onto the desktop, bounces, gets thrown and booped" width="360">
</p>

<h1 align="center">Lumio Squish</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-squish/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-squish/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/lumio-squish/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-squish?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-squish?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  A squishy little blob that lives on your Windows desktop.<br>
  Drag it, throw it, bounce it off the screen edges and boop it.<br>
  One small exe. No Java, no installer, no account, no network.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#the-squishies">The squishies</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---


## Real screenshot

The running window itself, not a mock-up: this is the pixel buffer the app hands to Windows, saved by the CI run on a Windows runner. The window is transparent, so it is shown on a plain dark backdrop.

<p align="center"><img src="assets/real-window.png" alt="Real screenshot of lumio-squish from the Windows CI runner"></p>

## What it does

- **Sits there being squishy.** It drops in, bounces a couple of times and settles on the bottom of your screen, breathing slowly.
- **Grab it and throw it.** Drag it anywhere and let go: it keeps the speed you gave it, flies, hits the walls and the floor, and squashes on impact.
- **Boop it.** Click it and it springs up with hearts. Do it again. It never gets tired of it.
- **Reacts to the floor.** Every landing flattens it for a moment and it wobbles back to round.
- **Stays out of the way.** It floats above your windows, never takes focus, and clicks pass straight through the empty space around it.

<p align="center"><img src="assets/skins.png" alt="Lime the slime, Mochi the cat, Boo the ghost, Sunny the star and Bean the pink bean" width="760"></p>

## The squishies

| Squishy | What it is |
|---|---|
| **Lime** | a green slime with no bones at all (default) |
| **Mochi** | a cat that is somehow also a jelly |
| **Boo** | a ghost with a very soft head |
| **Sunny** | a star that landed on your desktop |
| **Bean** | a pink bean, extremely squishable |

Right-click the tray icon to switch squishy, change the size (Tiny / Small / Medium / Large), pause it, put it back in the corner, or start it with Windows.

## Install

1. Open the [latest release](../../releases/latest) and download `lumio-squish-1.0.0-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `lumio-squish.exe`.
3. The blob drops in near the bottom right, and a little icon appears in the tray.

No installer, no admin rights, no background service, no account. Delete the folder to remove it (use **Quit** in the tray menu first, and turn off **Start with Windows** if you enabled it).

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash lumio-squish-1.0.0-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Drag it | it follows your cursor, stretched a little |
| Let go while moving | you threw it: it flies, bounces off walls and floor |
| Click it | boop: it jumps, squashes and throws hearts |
| Right-click the tray icon | Squishy, Size, Pause, Put it back in the corner, Start with Windows, Quit |
| Leave it alone | it rests at the bottom of the screen and breathes |

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **No keyboard hook, no screen capture.** It reads the cursor position and nothing else.
- **One config file**, `%AppData%\Lumio\Squish\config.json`, holding the squishy you picked, its size and where you left it.

## Why another desktop toy?

Most desktop pets are either a Java runtime with a mascot attached, or a physics-free sprite that walks around ignoring you. Squish is the other thing: a single native exe, under 3 MB, with real (simple) physics you can feel. Throw it at the wall and it squashes. That is the whole idea.

If you want a pet with a personality instead, try our other toy: [Lumio PawPal](https://github.com/lumiocraft/lumio-pawpal), a cat that follows your cursor.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-squish.git
cd lumio-squish
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o lumio-squish.exe ./cmd/lumio-squish
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/lumio-squish --gif` regenerates the README images on any OS (no window needed).

## How it works

- The blob is drawn by a small software renderer (`internal/blob`): ellipses, polygons and curves, anti-aliased by supersampling. Original art drawn in code, no image assets.
- Physics is a few dozen lines: gravity, velocity, restitution against the floor and the side walls, and a squash factor that eases back to 1.
- The window is a transparent layered Win32 window: per-pixel alpha, always on top, never focused, and fully transparent pixels let clicks through.
- The physics and mood live in `internal/blob/model.go` with no Windows code, which is what the unit tests cover. The Win32 layer is `internal/overlay`.
- Plain Go with direct Win32 calls via `golang.org/x/sys/windows`: no cgo, no GUI toolkit, no web view.

## Known limits

- Windows 10 and 11 only. The blob lives on the primary monitor's work area.
- Not code-signed, so SmartScreen warns the first time. That is expected for a free unsigned exe.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` builds the window and runs 240 physics frames), not by human eyes on a physical PC. If something feels off, please open an issue with your Windows version.
- It is always on top. Use **Pause** or quit it for full-screen games.

## License

MIT, see [LICENSE](LICENSE). The squishies are original art drawn in code by this project.

<p align="center">
  Made by <b>Lumio</b>: small, cute things for your desktop.<br>
  <a href="https://payhip.com/lumiodigitalshop">Payhip</a> &middot;
  <a href="https://www.redbubble.com/people/LumioDesignsCo/shop">Redbubble</a> &middot;
  <a href="https://ko-fi.com/lumiostudio">Ko-fi</a>
</p>
