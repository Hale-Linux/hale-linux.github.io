package main

import (
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestAddress(t *testing.T) {
	for _, c := range [][3]string{
		{"docs/use.md", "install.md#disk", "/docs/install/#disk"},
		{"tr/docs/use.md", "../LICENSE.md", "/tr/docs/licence/"},
		{"tr/docs/use.md", "../../pictures/a.webp", "/pictures/a.webp"},
		{"docs/use.md", "../tr/README.md", "/tr/"},
		{"LICENSE.md", "LICENSES/x.txt", source + "LICENSES/x.txt"},
		{"docs/use.md", "https://example.org", "https://example.org"},
		{"docs/use.md", "#here", "#here"},
	} {
		if got := address(c[0], c[1]); got != c[2] {
			t.Errorf("%s in %s: %s, want %s", c[1], c[0], got, c[2])
		}
	}
}

// Every link and picture inside the site leads somewhere, also the ones to a heading.
func TestNothingIsBroken(t *testing.T) {
	docs := os.Getenv("HALE_DOCS")
	if docs == "" {
		docs = "../hale"
	}
	out := filepath.Join(t.TempDir(), "site")
	if err := build(docs, out); err != nil {
		t.Fatal(err)
	}
	link, id := regexp.MustCompile(`(?:href|src)="([^"]*)"`), regexp.MustCompile(` id="([^"]*)"`)
	pages, found := map[string]string{}, 0
	err := fs.WalkDir(os.DirFS(out), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".html") {
			raw, _ := os.ReadFile(filepath.Join(out, p))
			pages[p] = string(raw)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for p, text := range pages {
		for _, m := range link.FindAllStringSubmatch(text, -1) {
			to, anchor, _ := strings.Cut(m[1], "#")
			if strings.Contains(m[1], "://") {
				continue
			}
			found++
			file := strings.TrimPrefix(to, "/")
			switch {
			case to == "":
				file = p
			case strings.HasSuffix(to, "/"):
				file += "index.html"
			}
			if _, err := os.Stat(filepath.Join(out, file)); err != nil {
				t.Errorf("%s: %s leads nowhere", p, m[1])
				continue
			}
			if anchor == "" {
				continue
			}
			ok := false
			for _, i := range id.FindAllStringSubmatch(pages[file], -1) {
				ok = ok || i[1] == unescape(anchor)
			}
			if !ok {
				t.Errorf("%s: no heading for %s", p, m[1])
			}
		}
	}
	if len(pages) != 2*len(documents)+3 || found < 200 {
		t.Errorf("%d pages with %d links", len(pages), found)
	}
}

func unescape(s string) string {
	if u, err := url.PathUnescape(s); err == nil {
		return u
	}
	return s
}
