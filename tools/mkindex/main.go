// Command mkindex writes index.json: every pack folder, its files and their checksums.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

type file struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

type pack struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Version int    `json:"version"`
	Files   []file `json:"files"`
}

// what the gock app installs: a widget's stylesheet, with an optional variation, and theme.json
var wanted = regexp.MustCompile(`^((bar|calendar|clock|control|media|panel|weather)(\.[A-Za-z0-9-]+)?\.css|theme\.json)$`)

func main() {
	dirs, err := os.ReadDir(".")
	check(err)
	var packs []pack
	for _, d := range dirs {
		meta, err := os.ReadFile(filepath.Join(d.Name(), "pack.json"))
		if !d.IsDir() || err != nil {
			continue
		}
		p := pack{Name: d.Name()}
		check(json.Unmarshal(meta, &p))
		entries, err := os.ReadDir(d.Name())
		check(err)
		for _, e := range entries {
			if !wanted.MatchString(e.Name()) {
				continue
			}
			data, err := os.ReadFile(filepath.Join(d.Name(), e.Name()))
			check(err)
			sum := sha256.Sum256(data)
			p.Files = append(p.Files, file{e.Name(), hex.EncodeToString(sum[:])})
		}
		slices.SortFunc(p.Files, func(a, b file) int { return compare(a.File, b.File) })
		packs = append(packs, p)
	}
	out, err := json.MarshalIndent(map[string]any{"packs": packs}, "", "  ")
	check(err)
	check(os.WriteFile("index.json", append(out, '\n'), 0o644))
	fmt.Println(len(packs), "packs")
}

func compare(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
