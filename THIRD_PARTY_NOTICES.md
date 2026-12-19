# Third-party notices

Loomfly's own code is released under the [MIT License](LICENSE). It bundles or links the
following third-party components, each under its own license. Full license texts are in
the [`licenses/`](licenses) folder.

| Component | Used for | License | Text |
|---|---|---|---|
| [go-webview2](https://github.com/jchv/go-webview2) (vendored in `third_party/`, one-line change to hide the URL status bar) | Native window with Microsoft Edge WebView2 | MIT | [licenses/go-webview2-MIT.txt](licenses/go-webview2-MIT.txt) |
| [go-winloader](https://github.com/jchv/go-winloader) | Loads the WebView2 loader DLL from memory | ISC | [licenses/go-winloader-ISC.md](licenses/go-winloader-ISC.md) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | Windows registry and system calls | BSD-3-Clause | [licenses/golang.org-x-sys-BSD-3.txt](licenses/golang.org-x-sys-BSD-3.txt) |
| [yaml.v3](https://github.com/go-yaml/yaml) | Reading and writing r2modman profile files | MIT and Apache-2.0 | [licenses/yaml.v3-MIT-Apache-2.0.txt](licenses/yaml.v3-MIT-Apache-2.0.txt), [NOTICE](licenses/yaml.v3-NOTICE.txt) |
| [marked](https://github.com/markedjs/marked) (`web/vendor/marked.min.js`) | Rendering mod READMEs and changelogs | MIT | [licenses/marked-MIT.md](licenses/marked-MIT.md) |
| [DOMPurify](https://github.com/cure53/DOMPurify) (`web/vendor/purify.min.js`) | Sanitizing rendered Markdown | Apache-2.0 or MPL-2.0 | [licenses/DOMPurify-Apache-2.0-OR-MPL-2.0.txt](licenses/DOMPurify-Apache-2.0-OR-MPL-2.0.txt) |
| [Geist and Geist Mono](https://github.com/vercel/geist-font) (`web/fonts/`) | Interface typeface | SIL Open Font License 1.1 | [licenses/Geist-OFL-1.1.txt](licenses/Geist-OFL-1.1.txt) |
| [Instrument Serif](https://github.com/Instrument/instrument-serif) (`web/fonts/instrument-serif-*`) | Display type in the Flower and Needle styles | SIL Open Font License 1.1 | [licenses/InstrumentSerif-OFL-1.1.txt](licenses/InstrumentSerif-OFL-1.1.txt) |
| [Cormorant Garamond](https://github.com/CatharsisFonts/Cormorant) (`web/fonts/cormorant-garamond-*`) | Display type in the Lace style | SIL Open Font License 1.1 | [licenses/CormorantGaramond-OFL-1.1.txt](licenses/CormorantGaramond-OFL-1.1.txt) |
| [Lucide](https://lucide.dev) icons (paths embedded in `web/app.js`) | Interface icons | ISC | [licenses/Lucide-ISC.txt](licenses/Lucide-ISC.txt) |

## Services and trademarks

- Mods, metadata and shared profile codes come from the public [Thunderstore](https://thunderstore.io) API.
  Each mod is the work of its author and is distributed under its own terms.
- Mods are loaded in-game by [BepInEx](https://github.com/BepInEx/BepInEx), installed from the
  `silksong_modding-BepInExPack_Silksong` package on Thunderstore.
- *Hollow Knight* and *Hollow Knight: Silksong* are trademarks of Team Cherry. Loomfly is an unofficial
  fan-made tool and is not affiliated with or endorsed by Team Cherry, Thunderstore or the BepInEx project.
  Loomfly's icon and artwork are original.
