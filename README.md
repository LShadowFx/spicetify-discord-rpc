<div align="center">
  <h1>🎧 Spicetify Discord RPC</h1>
  <p>A lightweight, invisible Discord Rich Presence for Spotify — powered by a Go sidecar and WebSockets.</p>

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Spicetify](https://img.shields.io/badge/Spicetify-Compatible-1DB954?style=for-the-badge&logo=spotify&logoColor=white)](https://spicetify.app/)
[![Discord](https://img.shields.io/badge/Discord_IPC-Ready-5865F2?style=for-the-badge&logo=discord&logoColor=white)](https://discord.com/developers)
[![License](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)](LICENSE)

</div>

---

## Why this over the default?

| Feature                 | Spotify Native       | This Project            |
| ----------------------- | -------------------- | ----------------------- |
| RAM usage               | ~shared with Spotify | **< 5 MB** (standalone) |
| Progress bar            | ❌                   | ✅ Visual text bar      |
| Custom text             | ❌                   | ✅ via `config.json`    |
| Album artwork           | ✅                   | ✅ HD from Spotify CDN  |
| Auto-start with Windows | ❌                   | ✅                      |
| Invisible process       | ❌                   | ✅ No console window    |

## Installation (Users)

**Requirements:** [Spicetify](https://spicetify.app/) installed and working.

1. Download the [latest release](../../releases/latest) (or clone this repo).
2. Extract anywhere on your PC.
3. Right-click `Install.ps1` → **Run with PowerShell**.
4. Open Spotify, play something. Done.

> No Go, no Node.js, no dependencies. The pre-compiled `spicetify-rpc.exe` is included.

## Configuration

After install, edit `sidecar/config.json` to customize your presence:

```json
{
	"client_id": "YOUR_DISCORD_APP_ID",
	"state_format": "{bar}",
	"details_format": "{title} - {artist}",
	"large_image": "{image}",
	"small_image": "",
	"button_text": ""
}
```

### Placeholders

| Placeholder | Description                                    |
| ----------- | ---------------------------------------------- |
| `{title}`   | Song name                                      |
| `{artist}`  | Artist name                                    |
| `{album}`   | Album name                                     |
| `{bar}`     | Animated progress bar (`0:50 ━━●─────── 3:20`) |
| `{image}`   | Auto-fetched album cover URL (HD)              |

### Optional features

- **Button:** Set `button_text` to something like `"Listen on Spotify"` to add a clickable button linking to the track.
- **Custom App ID:** Create your own application at [Discord Developer Portal](https://discord.com/developers/applications) and replace `client_id`. The app name becomes the "Playing" title.

## Architecture (Developers)

```
┌──────────────┐   WebSocket    ┌───────────────┐   IPC Pipe    ┌─────────┐
│ Spotify      │───────────────▶│ spicetify-rpc │─────────────▶│ Discord │
│ (rpc.js)     │  localhost:8410│ (Go binary)   │ \\.\pipe\     │         │
└──────────────┘                └───────────────┘ discord-ipc-0 └─────────┘
```

- `extension/rpc.js` — Injected into Spotify via Spicetify. Listens to player events, sends track data over WebSocket.
- `sidecar/main.go` — Receives JSON payloads, formats the presence, communicates with Discord via local IPC named pipe.

### Building from source

```bash
cd sidecar
go build -ldflags="-s -w -H=windowsgui" -o spicetify-rpc.exe
```

## Uninstall

```powershell
spicetify config extensions rpc.js-
spicetify apply
del "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\SpicetifyRPC.lnk"
taskkill /F /IM spicetify-rpc.exe
```

---

## 🌸 Discover Lycoris

If you enjoy my work, check out my main project: **[Lycoris](https://discord.gg/zTaGmaYJVq)**.

Lycoris is a powerful, multi-lingual Discord bot (available in 6 languages) designed to take your server to the next level. It features a complete modern dashboard, advanced music systems without restrictions, economy, utility, and reliable moderation tools to keep your community organized and entertained.

[![Join Support Server](https://img.shields.io/badge/Join_Lycoris_Server-Discord-5865F2?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/zTaGmaYJVq)

---

<div align="center">
  Made with ☕ by <a href="https://github.com/LShadowFx">Shadow</a>
</div>
