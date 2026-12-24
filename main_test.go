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

// front builds the site with the given state and returns both front pages.
func front(t *testing.T, r Release) map[string]string {
	t.Helper()
	docs := os.Getenv("HALE_DOCS")
	if docs == "" {
		docs = "../hale"
	}
	before := release
	release = r
	defer func() { release = before }()
	out := filepath.Join(t.TempDir(), "site")
	if err := build(docs, out); err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{}
	for lang, file := range map[string]string{"en": "index.html", "tr": "tr/index.html"} {
		raw, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			t.Fatal(err)
		}
		pages[lang] = string(raw)
	}
	return pages
}

// What is not out is not promised, and one switch each brings it onto the page.
func TestRelease(t *testing.T) {
	const medium = "https://example.org/hale.iso"
	for lang, text := range front(t, Release{Version: "9.9"}) {
		if strings.Contains(text, medium) || strings.Contains(text, `id="later"`) {
			t.Errorf("%s: the page offers what is not out", lang)
		}
		if n := strings.Count(text, `class="is-on"`); n != 1 {
			t.Errorf("%s: %d things are said to be out, want only the system", lang, n)
		}
	}
	for lang, text := range front(t, Release{Version: "9.9", Download: medium, Updates: true, Design: true, Panel: true, Apps: true}) {
		if n := strings.Count(text, `href="`+medium+`"`); n != 2 {
			t.Errorf("%s: %d links to the medium, want 2", lang, n)
		}
		if n := strings.Count(text, `class="is-on"`); n != 3 {
			t.Errorf("%s: %d things are said to be out, want 3", lang, n)
		}
		if !strings.Contains(text, `id="later"`) {
			t.Errorf("%s: the new features are missing", lang)
		}
	}
}

func TestFrontPage(t *testing.T) {
	outside := regexp.MustCompile(`<(?:img|script|link|source)[^>]*(?:src|href)="(?:https?:)?//`)
	for lang, text := range front(t, release) {
		if strings.Contains(text, "—") {
			t.Errorf("%s: a dash that is not wanted", lang)
		}
		if strings.Contains(text, "{home}") {
			t.Errorf("%s: a link was not filled in", lang)
		}
		if m := outside.FindString(text); m != "" {
			t.Errorf("%s: asks another server: %s", lang, m)
		}
	}
	for _, m := range moments {
		if css, _ := os.ReadFile("assets/home.css"); !strings.Contains(string(css), "#pick-"+m.ID+":checked") {
			t.Errorf("home.css does not show the moment %s", m.ID)
		}
	}
}
