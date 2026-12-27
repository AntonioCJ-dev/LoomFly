<p align="center">
  <img src="web/icon.svg" width="96" height="96" alt="Loomfly icon">
</p>

<h1 align="center">Loomfly</h1>

<p align="center">
  A mod manager for <b>Hollow Knight</b> and <b>Hollow Knight: Silksong</b>. Two games, one loader.<br>
  Browse and install mods in one click, with dependencies, profiles and updates handled for you.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download</b></a> (Windows, macOS, Linux) ·
  <a href="#features">Features</a> ·
  <a href="#screenshots">Screenshots</a> ·
  <a href="#building-from-source">Build</a> ·
  <a href="#translating">Translate</a> ·
  <a href="README.es.md">Español</a>
</p>

| Light | Dark |
|---|---|
| ![Loomfly in light](docs/browse-light.webp) | ![Loomfly in dark](docs/browse-dark.webp) |

## Features

- **Two games in one place**: *Hollow Knight: Silksong* mods from Thunderstore (loaded by BepInEx) and *Hollow Knight* mods from the community ModLinks list (loaded by the Modding API). Switch between them from the sidebar; each game keeps its own mods, profiles and settings.
- **Browse every mod**: search, categories, sorting, featured picks, and a detail panel with the README, changelog, versions and both directions of the dependency graph.
- **One-click install** with recursive dependency resolution. The mod loader (BepInEx or the Modding API) is installed automatically with your first mod.
- **Enable or disable mods without uninstalling them.** Enabling a mod enables what it needs; disabling or removing a mod warns you if others depend on it.
- **Updates** for mods and for the loader, individually or all at once. Unused dependencies can be cleaned up.
- **See what an update changes** before installing it, and what is new in the catalog since your last visit.
- **Install from a file**: drop a `.zip` or `.dll` (for example from Nexus Mods) anywhere on the window.
- **Profiles** to switch between mod sets. Share them as a code (for Silksong it also works in **r2modman** and **Gale**), or export/import `.r2z` files.
- **Profiles with their own saves and mod settings**, if you want: try a boss-rush setup without touching your main game. Your usual saves [are never moved](#how-a-profile-keeps-its-own-saves), so Steam Cloud only sees those.
- **A check before you play**: Loomfly tells you if a mod is missing something it needs, and fixes it, if it was made for another version of the game, or if the game has been updated since.
- **What has changed**: a list of everything you installed, updated, removed or switched, to put your mods back as they were at any point.
- **Vanilla mode**: launch the original game without uninstalling anything.
- **Mod settings editor** for `.cfg` and `.json` settings, with switches, dropdowns and sliders (or plain text). A backup is written before saving.
- **Logs**: live loader and Unity logs with warning/error filters.
- **With a controller, and on the Steam Deck**: every page can be used with a controller, and Loomfly can prepare itself for Steam's Game Mode ([how](#steam-deck)).
- **Tools for mod makers**: start a mod from a template, for either game, or link the project you have. Build it from Loomfly, and each build goes into the game. One button starts it, or restarts it, and you see only your mod's part of the log, with its exceptions and anything it is missing. When it's ready, Loomfly makes the zip that Thunderstore wants (or the entry that ModLinks wants), lets you try it as a new user would have it and, after an update of the game, says what your mod uses that is gone and what may be there instead. Turn them on in Settings.
- **Tell the author**: when a mod fails, a report with the error and the versions is written for you. You only say what you were doing.
- **Collections to start from**: boss practice, randomizer, debug and multiplayer, for both games. Choose the mods you want from each and Loomfly makes a profile with them.
- **The same mods as a friend**: paste their code, see what is different, and match it or make a separate profile.
- **Mods waiting for an update**: when a mod that may fail gets a new version, Loomfly looks inside and tells you whether it is made for your game.
- **Is this mod older than the game?** Loomfly finds out when your version of the game was made, and an icon on every mod tells whether it is from after that, from after *Sea of Sorrow*, or older and may not work as expected.
- **Which mod is failing?** Loomfly reads the logs of your last game, names the mod behind each error and lets you disable it. If the logs don't say, it finds the mod by turning half of them off at a time.
- **Save backups** before every game with mods, with a list to go back to any of them.
- **Go back to a mod's previous version** and pin it so it isn't updated.
- **Mods installed by hand** can be added to Loomfly without moving any file.
- **Ask for help** with one button: it copies your versions, your mods and what failed, without anything that says who you are.
- **Mod keys** in one place: see which key each mod uses, which ones clash, and change them.
- **Shortcuts, launch options and play time** for each profile, plus favourite mods. Duplicate a profile to try things on the copy.
- **Updates itself when you say so**: Loomfly tells you about a new version and, with one button, checks it, installs it and restarts. If it doesn't start, the previous one comes back. On macOS the button opens the download page.
- **Nine themes, light and dark**: *Needle* (default), *Abyss*, *Seafarer*, *Eclipse*, *Nightmare*, *Cocoon*, *Rosary*, *Steel Soul* and *Flower*, each with its own decoration, controls and scrollbars, and an animated transition. Ambient effects can be turned off for slower PCs.
- **10 languages**: English, Spanish, French, German, Italian, Brazilian Portuguese, Russian, Japanese, Korean and Simplified Chinese — the languages Silksong itself ships in.
- **Windows, macOS and Linux**, with the Steam, GOG and Xbox versions of the games, plus Proton, Heroic and Lutris on Linux.
- **Any screen**: from 640×400 windows to 4K and 21:9 / 32:9 ultrawide monitors. Window size and position are remembered.

## Screenshots

| Light | Dark |
|---|---|
| **Browse Hollow Knight mods** | |
| ![Browse Hollow Knight mods, light](docs/hollowknight-light.webp) | ![Browse Hollow Knight mods, dark](docs/hollowknight-dark.webp) |
| **Mod details** | |
| ![Mod details, light](docs/details-light.webp) | ![Mod details, dark](docs/details-dark.webp) |
| **Installed mods** | |
| ![Installed mods, light](docs/installed-light.webp) | ![Installed mods, dark](docs/installed-dark.webp) |
| **Profiles** | |
| ![Profiles, light](docs/profiles-light.webp) | ![Profiles, dark](docs/profiles-dark.webp) |
| **Mod settings** | |
| ![Mod settings, light](docs/mod-settings-light.webp) | ![Mod settings, dark](docs/mod-settings-dark.webp) |

### The nine styles

Every style has its own light and dark version. Change it in **Themes**, or press the sun or moon next to the logo to go from light to dark.

| Light | Dark |
|---|---|
| **Needle (default)** | |
| ![Needle (default), light](docs/style-needle-light.webp) | ![Needle (default), dark](docs/style-needle-dark.webp) |
| **Abyss** | |
| ![Abyss, light](docs/style-abyss-light.webp) | ![Abyss, dark](docs/style-abyss-dark.webp) |
| **Seafarer** | |
| ![Seafarer, light](docs/style-seafarer-light.webp) | ![Seafarer, dark](docs/style-seafarer-dark.webp) |
| **Eclipse** | |
| ![Eclipse, light](docs/style-eclipse-light.webp) | ![Eclipse, dark](docs/style-eclipse-dark.webp) |
| **Nightmare** | |
| ![Nightmare, light](docs/style-nightmare-light.webp) | ![Nightmare, dark](docs/style-nightmare-dark.webp) |
| **Cocoon** | |
| ![Cocoon, light](docs/style-cocoon-light.webp) | ![Cocoon, dark](docs/style-cocoon-dark.webp) |
| **Rosary** | |
| ![Rosary, light](docs/style-rosary-light.webp) | ![Rosary, dark](docs/style-rosary-dark.webp) |
| **Steel Soul** | |
| ![Steel Soul, light](docs/style-steel-soul-light.webp) | ![Steel Soul, dark](docs/style-steel-soul-dark.webp) |
| **Flower** | |
| ![Flower, light](docs/style-flower-light.webp) | ![Flower, dark](docs/style-flower-dark.webp) |

## Installing

### Windows

1. Download `Loomfly-windows.zip` from the [latest release](../../releases/latest) and extract it. Inside there's a single portable file, `Loomfly.exe` (also available on its own); there is no installer.
2. Run it. Loomfly looks for the games in Steam, GOG and the Xbox app. If one isn't found, choose its folder or executable yourself.
3. Install a mod and press **Play**.

**Requirements:** Windows 10 or 11 with [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) (included with Windows; if it's missing, Loomfly opens in your browser instead).

**“Windows protected your PC”:** the executable isn't code-signed, so SmartScreen may warn the first time. Choose *More info → Run anyway*. Every release is built by GitHub Actions from the code in this repository, and SHA-256 checksums are published with it.

### macOS and Linux

Download `Loomfly-macos-arm64.zip` (Apple Silicon) or `Loomfly-macos-amd64.zip` (Intel), or `Loomfly-linux-amd64.tar.gz` / `Loomfly-linux-arm64.tar.gz`.

- **macOS:** unzip and move **Loomfly.app** to Applications. It isn't notarised by Apple, so the first time right-click it and choose *Open*. If macOS says it is damaged, run `xattr -cr /Applications/Loomfly.app` once.
- **Linux:** extract and run `./Loomfly`, or `./install.sh` to add it to your applications menu.
- Loomfly opens in its own window when Chrome, Edge, Brave, Chromium or Vivaldi is installed, otherwise in your default browser. Closing the window quits it.
- Games are found in Steam (also Flatpak and Snap, and every library), Heroic, Lutris and `/Applications`; otherwise choose the folder in Loomfly's folder browser.
- **Linux with Steam:** Loomfly shows you one line for the game's launch options (`"…/Loomfly/steam-launch.sh" %command%`). With it, mods load whether the game is native or runs through Proton, your cloud saves are downloaded first, it works from Steam's library too, and profiles can have their own saves. It isn't available when Steam is a Flatpak or a Snap.
- **Silksong, native macOS build:** Loomfly starts the game through BepInEx's `run_bepinex.sh`. To start it from Steam with mods too, set the launch options to `./run_bepinex.sh %command%`.
- **Silksong through Wine, or with Steam as a Flatpak or Snap:** add `WINEDLLOVERRIDES="winhttp=n,b"` to the launch options or the game's environment (Loomfly shows this too). Hollow Knight needs nothing extra.

### Steam Deck

1. In **Desktop Mode**, download the Linux version, extract it and run `Loomfly`.
2. In **Settings → Steam Deck and controller**, press **Get it ready**. It installs Loomfly in your home folder, adds it to your Steam library and, if needed, installs Chromium for its window.
3. When Loomfly mentions the game's launch options, press **Do it for me**.
4. In **Game Mode**, Loomfly is in your library, under Non-Steam.

### Where Loomfly keeps things

| What | Silksong | Hollow Knight |
|---|---|---|
| Mods | `<game>/BepInEx/plugins/<Author-Mod>/` (same layout as r2modman and Gale) | `<game>/hollow_knight_Data/Managed/Mods/<Mod>/` (same layout as Scarab) |
| Disabled mods | `<game>/BepInEx/loomfly_disabled/` | `…/Mods/Disabled/` |
| Installed-mod records | `<game>/BepInEx/loomfly-state.json` | `…/Mods/loomfly-state.json` |

Settings, profiles and the download cache are in `%APPDATA%\Loomfly` on Windows, `~/Library/Application Support/Loomfly` on macOS and `~/.config/Loomfly` on Linux.

### How a profile keeps its own saves

With the Steam version, your usual saves stay where they are. Loomfly starts the game with another place to look for them:

- **Windows:** the game gets a stand-in for your user folder in `%APPDATA%\Loomfly\spaces`, made of links to the real one, where only the game's own folder is different. For that, while the game is open Loomfly adds one value to `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`: the place of `LocalLow`, which is the one Windows already uses. The links and the value are removed when the game closes.
- **Linux:** the same, with a stand-in for `~/.config`, or a copy of the game's Proton folder.

With other copies of the game on Windows, which have no cloud, the profile's saves are put in place before the game starts and yours come back when it closes, always with a backup. Loomfly keeps a backup of each profile's saves too.

To return a game to a clean install, use **Settings → Danger zone → Remove all modding**. Save files and profiles are not touched.

## Building from source

You need [Go](https://go.dev/dl/) 1.26 or later. Every build can be made from Windows, Linux or macOS; no C compiler is needed. The Windows executable:

```sh
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --arch amd64 --in winres/winres.json --out rsrc
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H windowsgui -s -w -X main.appVersion=1.0.0" -o dist/Loomfly.exe .
```

On Windows PowerShell, set the variables with `$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"` before `go build`.

macOS and Linux: build with `GOOS=darwin` or `GOOS=linux` (and `GOARCH=arm64` or `amd64`) into `dist/Loomfly-<macos|linux>-<arch>`, then `python3 packaging/package.py dist <version>` wraps them as `Loomfly.app` and a Linux `.tar.gz`.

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
| Supported games and their settings | `games.go` |
| Thunderstore API and catalog cache (Silksong) | `thunderstore.go` |
| ModLinks catalog and the Modding API (Hollow Knight) | `modlinks.go`, `hk_manager.go` |
| Game builds (Windows, Mac bundle, Linux, Proton/Wine) and native launching | `gamebuild.go`, `unixgame.go` |
| Starting the game from Steam on Linux | `steamwrap.go` |
| Profiles with their own saves | `ownplay.go`, `apart.go`, `apart_windows.go`, `spaces.go` |
| Collections (the list is in `collections.json`) | `collections.go` |
| Comparing with a friend's mods | `match.go` |
| Dates of the game and of the mods | `gamedate.go` |
| Mods made for another version of the game (reads .NET assemblies) | `modcheck.go`, `dotnet.go`, `waiting.go` |
| What has changed, and going back | `history.go` |
| Profile codes and `.r2z` files (r2modman/Gale compatible) | `share.go` |
| Local HTTP API used by the interface (bound to 127.0.0.1, token-protected) | `server.go` |
| Window, DPI-aware sizing, single instance | `window_windows.go`, `window_other.go`, `main.go` |
| Game detection, file dialogs, protocol handler | `platform_windows.go`, `platform_other.go`, `browse.go` |
| Release packages for macOS and Linux | `packaging/` |
| Backend messages in every language | `i18n.go`, `i18n_backend.go` |
| Interface (HTML/CSS/JS, embedded in the executable) | `web/` |
| Interface translations | `web/locales/*.js` |

### Releasing

Pushing a version tag builds Windows, macOS and Linux downloads and publishes a GitHub release automatically:

```sh
git tag v2.1.0
git push origin v2.1.0
```

Every push and pull request also runs the checks and uploads a test build as a workflow artifact.

## Translating

Interface texts live in `web/locales/<language>.js`; backend messages (errors and progress) live in `i18n_backend.go`.

- To **fix a translation**, edit the text and keep the `{placeholders}` exactly as they are.
- To **add a language**, copy `web/locales/en.js`, translate it, add a `<script>` line for it in `web/index.html` and an entry in `LANGS` in `web/i18n.js`, then add a block to `i18n_backend.go`.
- Plurals use the [CLDR categories](https://www.unicode.org/cldr/charts/latest/supplemental/language_plural_rules.html) of each language (`one`, `few`, `many`, `other`…).
- Run `node scripts/check-i18n.js` and `go test ./...`: they report missing keys, mismatched placeholders and missing plural forms.

## Contributing

The collections are in [`collections.json`](collections.json): Loomfly reads them from this repository, so a change there reaches everyone without a new version.

Issues and pull requests are welcome. Please run the checks above before opening a pull request, and keep the interface text in every language up to date (the CI fails otherwise).

## Code signing policy

Loomfly is applying to the [SignPath Foundation](https://signpath.org) open-source programme. Once accepted, Windows releases will use free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org). Until then the Windows program is not signed.

- **Committers and reviewers:** [AntonioCJ-dev](https://github.com/AntonioCJ-dev)
- **Approvers:** [AntonioCJ-dev](https://github.com/AntonioCJ-dev)

Every download is built by [GitHub Actions](.github/workflows/release.yml) from a version tag of this repository. Each release includes `SHA256SUMS.txt`, and for versions after 2.4.0 you can check where a file was built with `gh attestation verify Loomfly.exe --repo AntonioCJ-dev/LoomFly`.

### Privacy

Loomfly has no accounts, ads, analytics or telemetry, and it doesn't collect personal data. It connects to:

- **Thunderstore**, for the Silksong catalog, mod pages, images and downloads. When you press *Share code*, the profile's list of mods and their settings are uploaded there.
- **GitHub** and the sites where Hollow Knight mods are hosted, for the ModLinks catalog, mod pages and downloads.
- **GitHub**, to see whether there is a new version of Loomfly. Turn it off in *Settings → Loomfly*.

Those services see your IP address, as with any website, and have their own privacy policies. Play time, saves and settings never leave your computer.

## License and credits

Loomfly is released under the [MIT License](LICENSE). It includes third-party components under their own licenses; see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

Mods are provided by their authors through [Thunderstore](https://thunderstore.io) and loaded with [BepInEx](https://github.com/BepInEx/BepInEx).

*Hollow Knight* and *Hollow Knight: Silksong* are trademarks of Team Cherry. Loomfly is an unofficial, fan-made tool and is not affiliated with or endorsed by Team Cherry or Thunderstore.
