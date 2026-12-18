# widget-themes

Packs of stylesheets for [Gock](https://github.com/lucasassuncao/gock): each folder restyles the bars and panels, and brings a theme for the gallery.

Gock reads the file list of the newest commit of `main` and downloads the files of that same commit into `~/.gock/widget-themes/<pack>/`. A pack shows as an update whenever any of its files changed.

## A pack

```
<pack>/
  theme.json                 the theme for the gallery (a theme exported from Gock), with "pack": "<pack>"
  <widget>.css               bar, calendar, clock, control, media, panel, weather
  <widget>.<variation>.css   a variation, listed as "Pack · Variation" in the panels' dropdowns
```

A pack may have as many files as it wants. Other files are ignored, and each file may be up to 512 KiB.
