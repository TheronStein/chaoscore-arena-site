# ChaosCore Arena

[Visit arena.chaoscore.org](https://arena.chaoscore.org) · [Theron Steinbrecher](https://theronstein.com/projects#code) · Go · templ · SQLite · htmx

[![ChaosCore Arena website artwork](static/img/og.jpg)](https://arena.chaoscore.org)

A guide to seven competitive modes, 36 capture-the-flag arenas and the Major League Chaos career. The website connects team selection, match rules and stadium previews with a single map catalog.

## Follow a map through the site

1. **Start with [CTF01](content/data/maps.yaml).** Its record combines team size, compatible modes, floor area and a route description. The [importer](tools/import_previews.py) pairs the records with exported map images.
2. **Check the inputs.** The [content loader](internal/content/load.go) validates the catalog before the site builds its SQLite index. The [tests](internal/content/content_test.go) include the real content tree.
3. **Open the [map browser](views/home.templ).** Compare a full page load with a selection made through [client-side navigation](static/site.js). The [league guide](content/pages/league.md) explains how a season advances to the playoffs.

The public snapshot contains a silent trailer with English captions and separate Rex Volt voice clips. The live site has the full mix. To enable the optional menu player locally, provide your own `static/menu-theme.mp3` before building. Regenerating gallery images requires the separate `map_previews.zip` export at the project root.

## Run locally

Use Go 1.27.4 or newer. Generated Go views, static files and the public content are included.

```sh
go test ./...
go run . import
go run .
```

Open [127.0.0.1:8093](http://127.0.0.1:8093). The import command validates the content and rebuilds the SQLite index in `data/`. The server also runs this step on startup. Set `DATA_DIR` to use a different writable directory.

The [editing guide](content/README.md) covers Markdown and YAML. Run `templ generate` after editing a `.templ` file. On x86-64 Linux, `nix develop` provides the tools and the `site-dev` live reload command. Use `nix build` to package the server.

This is a public source snapshot. Deployment settings stay outside the project. The site includes [htmx](https://htmx.org/) and font notices under [static](static/). Credits for artwork and game content remain with their creators.
