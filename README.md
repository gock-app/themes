# widget-themes

Packs of stylesheets for [Gock](https://github.com/lucasassuncao/gock): each folder restyles the bars and panels, and brings a theme for the gallery.

Gock reads `index.json` from the newest commit of `main` and downloads the files of that same commit, checking each against its SHA-256. A pack lands in `~/.gock/widget-themes/<pack>/`.

## A pack

```
<pack>/
  pack.json        {"title": "Nord", "version": 1}: raise the version to offer an update
  theme.json       the theme of the gallery (a theme exported from Gock), with "pack": "<pack>"
  <widget>.css     bar, calendar, clock, control, media, panel, weather
  <widget>.<variation>.css   a variation, listed as "Nord · Variation" in the panels' dropdowns
```

A pack may have as many files as it wants; only the names above are installed, and a file may be up to 512 KiB.

## Publishing a change

```
go run ./tools/mkindex
```

rewrites `index.json` with the files and checksums. Commit it with the change; a pack with a new `version` shows as an update.
