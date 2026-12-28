# Tag Cloud for Monbooru — contract 2

A native-feeling Tag Cloud page for Monbooru, built from Bookbooru's Tag Cloud implementation and using the **contract 2** plugin surface with a real top-menu `nav` slot.

![Tag Cloud plugin showing a dark theme, tag cloud and compact controls](https://raw.githubusercontent.com/GideonLovecraft/monbooru-tag-cloud/main/docs/screenshot.webp)

This repository previously carried the contract-1 Python plugin. It now carries the contract-2 Go rewrite; the old Python implementation is deprecated and removed from the current tree (it remains in this repository's history).

## Requirements

- Monbooru **dev** with plugin contract 2
- Read permission for the plugin (no write, delete or inference grants requested)
- Go 1.27.5+ to build

## Install

From this repository:

```powershell
go test ./...
go build -trimpath -o tag-cloud.exe .
```

Create a folder named `tag-cloud` inside Monbooru's `plugins` folder and copy:

```text
tag-cloud/
  tag-cloud.exe
  plugin.toml
  README.md
  LICENSE
```

The static files, fonts and HTML are embedded in the executable. Restart Monbooru if needed, enable **tag-cloud** in Settings → Plugins, and approve its read-only pairing. The **Tag Cloud** item appears in the top menu and opens `/p/tag-cloud/cloud/`.

Linux builds use `go build -trimpath -o tag-cloud .` and `command = "./tag-cloud"`.

## What it does

- Reads categories and tags through the paired Monbooru API.
- Respects Monbooru's `X-Monbooru-Ceiling` header: tag usage counts include only images visible at the user's rating ceiling, and hidden-only tags are left out.
- Builds the same centred, collision-checked, aspect-balanced cloud as Bookbooru.
- Category scope presets: **Core** (exactly general, artist, copyright and character), **All tags**. There is no separate Meta preset.
- Category chips with Monbooru's theme-mapped category colours, plus a Mono mode.
- Popularity or seeded Random placement.
- Short angle toggles: **H**, **HV25**, **HV50**, **ANGLE**.
- 25 explicit fonts plus **Random by category** (one coherent seeded font per category).
- Text size, size spread and spacing sliders. Settings apply immediately.
- Local saved presets in the browser and 2× PNG export of the placed cloud.
- Real tag links remain keyboard-accessible and open Monbooru search in the top window.

The bundled fonts include OFL-licensed Latin/Cyrillic faces. Extra system font choices light up when those families are installed; otherwise their CSS stacks fall back gracefully.

## How it works

`main.go` hosts the page and assets with the official contract-2 Go SDK. `cloud.go` builds the page state, reads:

- `GET /api/v1/categories`
- `GET /api/v1/tags?category=…&sort=usage&order=desc&limit=…&show_zero=0&type=tag`

and merges the selected categories into one ranked list. Tags are read in pages of up to 500, and the cloud can show up to 250 tags. Under a rating ceiling, visible usage is counted through the image search API.

The browser-side `static/tag-cloud.js` is the Bookbooru packer/renderer. `static/tag-cloud.css` and the bundled font faces also come from Bookbooru, with a small Monbooru theme-compatibility block. The page loads Monbooru's `/static/shared/base.css`, `/static/main.css` and `/theme.css`, so active themes and category colour remaps apply inside the iframe.

## Development

```powershell
go test ./...
monbooru plugin check .
```

The plugin declares contract 2, version 2.0.2, a read grant and a single `nav` slot (`id = "cloud"`, path `/cloud/{gallery}/`).

## Licence and credit

AGPL-3.0. Tag Cloud and its renderer are derived from [Bookbooru](https://github.com/GideonLovecraft/bookbooru) (also AGPL-3.0). The bundled fonts remain under their respective OFL licences in `static/fonts/`.
