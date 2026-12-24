<div align="center">

<img src="docs/images/icon.png" width="112" alt="OBS Now Playing icon">

# OBS Now Playing

**Show the music playing on your computer in OBS. One small file, no Spotify login.**

[![Release](https://img.shields.io/github/v/release/Kiwi0-0iwiK/obs-now-playing?color=ff7d95)](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest)
[![Build](https://img.shields.io/github/actions/workflow/status/Kiwi0-0iwiK/obs-now-playing/build.yml?branch=main)](https://github.com/Kiwi0-0iwiK/obs-now-playing/actions/workflows/build.yml)
![Platforms](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-7a6ff0)

English · [繁體中文](README.zh-TW.md)

[**Download**](#download) · [Get started](#get-started) · [Styles](#styles) · [Chrome extension](#chrome-extension) · [FAQ](#faq)

<img src="docs/images/demo.webp" width="820" alt="The overlay on a stream, fading from one song to the next and scrolling a long title">

</div>

## Features

- **Works with what you already use.** Spotify, Apple Music, foobar2000, VLC, YouTube in a browser, and anything else that shares its media info with your system.
- **Drag to set up.** Open the app, drag one button into OBS, done.
- **Five styles** that take their colors from the album cover. Adjust size, color, corner, font, or write your own CSS.
- **Pick the app to show,** or let it follow whichever one started playing last.
- **Safe for streaming.** Browsers stay hidden until you allow them, so private video titles don't end up on stream.
- **Profiles as plain text.** Keep one per scene, share them, and edit them live in any text editor.
- **Quiet by design.** It rests while neither OBS nor the settings page is open, and only goes online for album covers or when you click *Check for updates*.
- **English and Traditional Chinese,** switchable in the settings page.

## Download

| System | File |
|---|---|
| Windows 10 (1809 or later), 11 | [obs-now-playing-windows.zip](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-windows.zip) |
| macOS 13 or later (Intel and Apple silicon) | [obs-now-playing-mac.zip](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-mac.zip) |
| Linux x64 | [obs-now-playing-linux-x64.tar.gz](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-linux-x64.tar.gz) |
| Linux arm64 | [obs-now-playing-linux-arm64.tar.gz](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-linux-arm64.tar.gz) |

> [!NOTE]
> Used with OBS on Windows 11. Tested on macOS 14.5 (Apple silicon) without OBS. The Linux build has only been through automated tests. If something is off, please [open an issue](https://github.com/Kiwi0-0iwiK/obs-now-playing/issues).

## Get started

1. Unzip and open the app. The settings page opens in your browser.
2. Drag **Drag me into OBS** onto your OBS canvas.
3. Play some music.

To change settings later, open the app again.

The app is not code-signed, so your system will warn you the first time:

<details>
<summary><b>Windows</b>: “Windows protected your PC”</summary>
<br>

Click **More info**, then **Run anyway**.

</details>

<details>
<summary><b>macOS</b>: the app is blocked, and asks to control Spotify</summary>
<br>

1. Move `OBS Now Playing.app` to **Applications** and open it. macOS blocks it.
2. Go to **System Settings → Privacy & Security**, scroll down to **Security**, click **Open Anyway**, and enter your password. In Terminal, `xattr -cr "/Applications/OBS Now Playing.app"` does the same.
3. When asked whether it may control Spotify or Music, choose **Allow**. The app only reads the title, cover and position. Without it there is no cover, and the song may go missing while another app is playing. You can change this later under **Privacy & Security → Automation**.

</details>

<details>
<summary><b>Linux</b></summary>
<br>

Unpack the archive and run `./obs-now-playing`. It reads any player that supports MPRIS.

</details>

## Styles

<img src="docs/images/styles.webp" alt="The five styles: Card, Vinyl, Pill, Poster and Text only">

Everything is set on one page, and the preview updates as you go:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/settings-dark.webp">
  <img src="docs/images/settings.webp" alt="The settings page">
</picture>

## Profiles

Click **Save as new** to keep a different look for each scene, then switch from the **Profile** menu.

Each profile is a `.txt` file in the `profiles` folder. Copy one to share it, or drop one in to use it. Changes show up in OBS as soon as you save:

```ini
style = disc
size = 130
position = bottom-left
only-on-song-change = on
```

## Chrome extension

Your system only knows that “Chrome is playing”, and only about the tab that started last. The included extension adds:

- the site name, such as YouTube or Bilibili
- a switch to another playing tab when the current one pauses
- covers for browser playback on macOS

It works in Chrome, Edge and Brave:

1. Open `chrome://extensions` and turn on **Developer mode**.
2. Click **Load unpacked** and choose the `chrome-extension` folder that came with the app. Keep the folder where it is; Chrome reads from it.

<details>
<summary>What the extension reads</summary>
<br>

It only looks at tabs that are making sound, never at incognito windows, and only talks to the app on your computer. On most sites it reads the domain and title. On music and video sites (listed under `host_permissions` in [`manifest.json`](app/chrome-extension/manifest.json)) it also reads the song, artist, cover address and position, and the app downloads the cover from that address.

</details>

## Updating

Click **Check for updates** at the bottom of the settings page, then click again to install. Your settings are kept, and if anything goes wrong you stay on the version you have.

The app never checks by itself. When you click, GitHub sees your IP address, but not your songs or settings. Versions before 0.6.0 don't have the button: download the new version once and open it.

## FAQ

<details>
<summary>My browser is playing, but nothing shows up</summary>
<br>

Browsers and unknown apps are hidden until you tick **Allow in Automatic** next to them on the settings page.

</details>

<details>
<summary>The overlay is empty after starting OBS</summary>
<br>

OBS was opened before the app. Refresh the browser source in OBS. Turn on **Start in the background when I log in** to avoid this.

</details>

<details>
<summary>MPC-HC doesn't show up</summary>
<br>

In MPC-HC, open **Options → Player → User Interface**, tick the option to control it through the Windows interface (SMTC), and restart MPC-HC.

</details>

<details>
<summary>Limits on macOS</summary>
<br>

Apart from Spotify and Music, macOS only reports one playing app at a time. Chrome with the extension isn't affected. Safari has no cover or site name and disappears from the list when another app starts, so Chrome is the better choice for playback.

</details>

<details>
<summary>Game sounds and voice chat don't show up</summary>
<br>

They have no song information to show.

</details>

<details>
<summary>How do I remove it?</summary>
<br>

Turn off **Start in the background when I log in**, click **Quit**, and delete the app folder. The remaining settings are in:

- Windows: `%AppData%\obs-now-playing`
- macOS: `~/Library/Application Support/obs-now-playing`
- Linux: `~/.config/obs-now-playing`

</details>

## Build from source

You need Go 1.27 or later.

```sh
go test ./app
go run ./tools/pack 0.7.0   # writes all platforms to dist/
```

`obs-now-playing -dump` prints what the app can read right now, which helps when reporting a problem.

To add a language, copy [`zh-TW.json`](app/web/i18n/zh-TW.json), translate it, and add it to the list in [`i18n.go`](app/i18n.go). The tests report anything missing.

## License

No license has been chosen yet, so all rights are reserved by the author. Third-party software is listed in [THIRD-PARTY-LICENSES.txt](THIRD-PARTY-LICENSES.txt).
