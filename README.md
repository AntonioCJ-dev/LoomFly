<p align="center">
  <img src="web/icon.svg" width="96" height="96" alt="Loomfly icon">
</p>

<h1 align="center">Loomfly</h1>

<p align="center">
  A mod manager for <b>Hollow Knight: Silksong</b>, in the spirit of Lumafly.<br>
  Browse and install Thunderstore mods in one click, with dependencies, profiles and updates handled for you.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a> ·
  <a href="#features">Features</a> ·
  <a href="#building-from-source">Build</a> ·
  <a href="#translating">Translate</a> ·
  <a href="README.es.md">Español</a>
</p>

![Loomfly in the Void theme](docs/screenshot-void.jpg)

## Features

- **Browse every Silksong mod on Thunderstore**: search, categories, sorting, featured picks, and a detail panel with the README, changelog, every version and both directions of the dependency graph.
- **One-click install** with recursive dependency resolution. BepInEx (the mod loader) is installed automatically with your first mod.
- **Enable or disable mods without uninstalling them.** Enabling a mod enables what it needs; disabling or removing a mod warns you if others depend on it.
- **Updates** for mods and for BepInEx, individually or all at once. Unused dependencies can be cleaned up.
- **Install from a file**: drop a `.zip` or `.dll` (for example from Nexus Mods) anywhere on the window.
- **Profiles** to switch between mod sets. Share them as a code that also works in **r2modman** and **Gale**, or export/import `.r2z` files.
- **Vanilla mode**: launch the original game without uninstalling anything.
- **Mod settings editor** for BepInEx `.cfg` files, with switches, dropdowns and sliders (or plain text). A backup is written before saving.
- **Logs**: live BepInEx and Unity logs with warning/error filters.
- **“Install with Mod Manager”** buttons on the Thunderstore website can open Loomfly (optional).
- **Two themes and two styles**: *Silk* (light) and *Void* (dark), each drawn in one of seven styles — *Flower* (default), *Abyss*, *Needle*, *Lace*, *Corsair*, *Grimm* and *Eclipse* — with their own decoration and controls, and an animated transition. Ambient effects can be turned off for slower PCs.
- **10 languages**: English, Spanish, French, German, Italian, Brazilian Portuguese, Russian, Japanese, Korean and Simplified Chinese — the languages Silksong itself ships in.
- **Any screen**: from 640×400 windows to 4K and 21:9 / 32:9 ultrawide monitors. Window size and position are remembered.

| Silk theme | Mod details |
|---|---|
| ![Silk theme](docs/screenshot-silk.jpg) | ![Mod details](docs/screenshot-detail.jpg) |
| **Installed mods** | **Profiles** |
| ![Installed mods](docs/screenshot-installed.jpg) | ![Profiles](docs/screenshot-profiles.jpg) |

## Installing

1. Download `Loomfly.exe` from the [latest release](../../releases/latest). It's a single portable file; there is no installer.
2. Run it. Loomfly looks for the game in Steam, GOG and the Xbox app. If it isn't found, choose `Hollow Knight Silksong.exe` yourself.
3. Install a mod and press **Play**.

**Requirements:** Windows 10 or 11 with [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) (included with Windows; if it's missing, Loomfly opens in your browser instead).

**“Windows protected your PC”:** the executable isn't code-signed, so SmartScreen may warn the first time. Choose *More info → Run anyway*. Every release is built by GitHub Actions from the code in this repository, and a SHA-256 checksum is published next to the executable.

### Where Loomfly keeps things

| What | Where |
|---|---|
| Mods | `<game>\BepInEx\plugins\<Author-Mod>\` (same layout as r2modman and Gale) |
| Disabled mods | `<game>\BepInEx\loomfly_disabled\` |
| Installed-mod records | `<game>\BepInEx\loomfly-state.json` |
| Settings, profiles, download cache | `%APPDATA%\Loomfly\` |

To return the game to a clean install, use **Settings → Danger zone → Remove all modding**. Save files and profiles are not touched.

## Building from source

You need [Go](https://go.dev/dl/) 1.26 or later. The Windows executable can be built from Windows, Linux or macOS:

```sh
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --arch amd64 --in winres/winres.json --out rsrc
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H windowsgui -s -w -X main.appVersion=1.0.0" -o dist/Loomfly.exe .
```

On Windows PowerShell, set the variables with `$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"` before `go build`.

**Development:** `go run .` on Linux or macOS starts the backend and opens the interface in your browser, which is handy for working on the UI (set `LOOMFLY_DATA` to use a separate data folder).

**Checks** (the same ones CI runs):

```sh
go vet ./... && GOOS=windows go vet ./...
go test ./...
node scripts/check-i18n.js
```

### How it works

| Part | Files |
|---|---|
| Install, dependencies, enable/disable, profiles, updates | `manager.go` |
| Thunderstore API and catalog cache | `thunderstore.go` |
| Profile codes and `.r2z` files (r2modman/Gale compatible) | `share.go` |
| Local HTTP API used by the interface (bound to 127.0.0.1, token-protected) | `server.go` |
| Window, DPI-aware sizing, single instance | `window_windows.go`, `main.go` |
| Game detection, file dialogs, protocol handler | `platform_windows.go` |
| Backend messages in every language | `i18n.go`, `i18n_backend.go` |
| Interface (HTML/CSS/JS, embedded in the executable) | `web/` |
| Interface translations | `web/locales/*.js` |

### Releasing

Pushing a version tag builds `Loomfly.exe` and publishes a GitHub release automatically:

```sh
git tag v1.0.0
git push origin v1.0.0
```

Every push and pull request also runs the checks and uploads a test build as a workflow artifact.

## Translating

Interface texts live in `web/locales/<language>.js`; backend messages (errors and progress) live in `i18n_backend.go`.

- To **fix a translation**, edit the text and keep the `{placeholders}` exactly as they are.
- To **add a language**, copy `web/locales/en.js`, translate it, add a `<script>` line for it in `web/index.html` and an entry in `LANGS` in `web/i18n.js`, then add a block to `i18n_backend.go`.
- Plurals use the [CLDR categories](https://www.unicode.org/cldr/charts/latest/supplemental/language_plural_rules.html) of each language (`one`, `few`, `many`, `other`…).
- Run `node scripts/check-i18n.js` and `go test ./...`: they report missing keys, mismatched placeholders and missing plural forms.

## Contributing

Issues and pull requests are welcome. Please run the checks above before opening a pull request, and keep the interface text in every language up to date (the CI fails otherwise).

## License and credits

Loomfly is released under the [MIT License](LICENSE). It includes third-party components under their own licenses; see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

Mods are provided by their authors through [Thunderstore](https://thunderstore.io) and loaded with [BepInEx](https://github.com/BepInEx/BepInEx).

*Hollow Knight* and *Hollow Knight: Silksong* are trademarks of Team Cherry. Loomfly is an unofficial, fan-made tool and is not affiliated with or endorsed by Team Cherry or Thunderstore.
