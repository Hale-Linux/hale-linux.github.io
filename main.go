// Command site builds the website of Hale: two front pages from templates/, and every document of
// the repository "hale" in both languages. The documents are written there and only there.
//
//	go run . [-docs ../hale] [-out build]
package main

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const source = "https://github.com/Hale-Linux/hale/blob/main/"

// documents in the order of the menu: the file in the repository and the address on the site.
var documents = []struct{ File, Slug string }{
	{"docs/install.md", "docs/install"},
	{"docs/use.md", "docs/use"},
	{"docs/memo.md", "docs/memo"},
	{"docs/design.md", "docs/design"},
	{"docs/apps.md", "docs/apps"},
	{"docs/updates.md", "docs/updates"},
	{"docs/faq.md", "docs/faq"},
	{"docs/architecture.md", "docs/architecture"},
	{"docs/building.md", "docs/building"},
	{"docs/testing.md", "docs/testing"},
	{"SECURITY.md", "docs/security"},
	{"CONTRIBUTING.md", "docs/contributing"},
	{"LICENSE.md", "docs/licence"},
}

type link struct{ Title, URL string }

type page struct {
	Lang, Title, About string
	URL, Other         string // this page, and the same one in the other language
	Home               string
	Menu               []link
	Body               template.HTML
	Source             string
	Release            Release
}

// T is the sentence in the language of the page.
func (p page) T(tr, en string) template.HTML {
	if p.Lang == "tr" {
		return template.HTML(tr)
	}
	return template.HTML(en)
}

func main() {
	docs := flag.String("docs", "../hale", "the repository with the documents")
	out := flag.String("out", "build", "where the site goes")
	flag.Parse()
	if err := build(*docs, *out); err != nil {
		log.Fatal(err)
	}
}

func build(docs, out string) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	pages, err := template.New("").Funcs(template.FuncMap{"asset": asset}).ParseGlob("templates/*.html")
	if err != nil {
		return err
	}
	for _, lang := range []string{"en", "tr"} {
		base := "/"
		if lang == "tr" {
			base = "/tr/"
		}
		var all []page
		var menu []link
		for _, d := range documents {
			file := path.Join(strings.Trim(base, "/"), d.File)
			raw, err := os.ReadFile(filepath.Join(docs, file))
			if err != nil {
				return err
			}
			title, about, body, err := render(raw, file)
			if err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
			p := page{Lang: lang, Title: title, About: about, Home: base, URL: base + d.Slug + "/", Other: other(base) + d.Slug + "/", Body: body, Source: source + file, Release: release}
			menu = append(menu, link{title, p.URL})
			all = append(all, p)
		}
		for _, p := range all {
			p.Menu = menu
			if err := write(pages, "document.html", out, p); err != nil {
				return err
			}
		}
		if err := write(pages, "home.html", out, page{Lang: lang, Home: base, URL: base, Other: other(base), Menu: menu, Release: release}); err != nil {
			return err
		}
	}
	if err := write(pages, "lost.html", out, page{Lang: "en", Home: "/", URL: "/404.html", Release: release}); err != nil {
		return err
	}
	if err := os.CopyFS(filepath.Join(out, "assets"), os.DirFS("assets")); err != nil {
		return err
	}
	pictures, err := fs.Sub(os.DirFS(docs), "pictures")
	if err != nil {
		return err
	}
	return os.CopyFS(filepath.Join(out, "pictures"), pictures)
}

// asset is the address of a style sheet or a script. It changes with what is in the file: browsers and the
// servers before the site keep an old one for hours, and would show the new page with it.
func asset(name string) (string, error) {
	raw, err := os.ReadFile(filepath.Join("assets", name))
	return fmt.Sprintf("/assets/%s?v=%.4x", name, sha256.Sum256(raw)), err
}

func other(base string) string {
	if base == "/" {
		return "/tr/"
	}
	return "/"
}

func write(pages *template.Template, name, out string, p page) error {
	var b bytes.Buffer
	if err := pages.ExecuteTemplate(&b, name, p); err != nil {
		return err
	}
	file := filepath.Join(out, filepath.FromSlash(p.URL))
	if strings.HasSuffix(p.URL, "/") {
		file = filepath.Join(file, "index.html")
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, b.Bytes(), 0o644)
}

// The line below the title that leads to the other language and to the overview: the site has a menu.
var between = regexp.MustCompile(`(?m)\A(#[^\n]*\n+)\*\[[^\n]*\]\([^\n]*\)[^\n]*\*\n`)

func render(raw []byte, file string) (title, about string, body template.HTML, err error) {
	raw = between.ReplaceAll(raw, []byte("$1"))
	md := goldmark.New(goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithASTTransformers(util.Prioritized(links{file}, 100))))
	doc := md.Parser().Parse(text.NewReader(raw), parser.WithContext(parser.NewContext(parser.WithIDs(&ids{seen: map[string]int{}}))))
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level == 1 && title == "" {
			title = plain(h, raw)
		}
		if _, ok := n.(*ast.Paragraph); ok && about == "" {
			about = plain(n, raw)
		}
	}
	if title == "" {
		return "", "", "", fmt.Errorf("no title")
	}
	var b bytes.Buffer
	if err := md.Renderer().Render(&b, raw, doc); err != nil {
		return "", "", "", err
	}
	html := strings.ReplaceAll(strings.ReplaceAll(b.String(), "<table>", `<div class="wide"><table>`), "</table>", "</table></div>")
	return title, about, template.HTML(html), nil
}

func plain(n ast.Node, raw []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			b.Write(t.Segment.Value(raw))
			if t.SoftLineBreak() {
				b.WriteByte(' ')
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// ids names headings the way GitHub does, so that the links between the documents fit both places.
type ids struct{ seen map[string]int }

var dropped = regexp.MustCompile(`[^\p{L}\p{N}\p{M} _-]`)

func (i *ids) Generate(value []byte, _ ast.NodeKind) []byte {
	id := strings.ReplaceAll(dropped.ReplaceAllString(strings.ToLower(strings.TrimSpace(string(value))), ""), " ", "-")
	n := i.seen[id]
	i.seen[id]++
	if n > 0 {
		id = fmt.Sprintf("%s-%d", id, n)
	}
	return []byte(id)
}
func (i *ids) Put(value []byte) { i.seen[string(value)]++ }

// links turns the links between files into addresses of the site; what has no page leads to GitHub.
type links struct{ file string }

func (l links) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			n.Destination = []byte(address(l.file, string(n.Destination)))
		case *ast.Image:
			n.Destination = []byte(address(l.file, string(n.Destination)))
			n.SetAttributeString("loading", []byte("lazy"))
		}
		return ast.WalkContinue, nil
	})
}

func address(file, to string) string {
	if strings.Contains(to, "://") || strings.HasPrefix(to, "#") || strings.HasPrefix(to, "mailto:") {
		return to
	}
	target, anchor, found := strings.Cut(to, "#")
	if found {
		anchor = "#" + anchor
	}
	target = path.Join(path.Dir(file), target)
	if strings.HasPrefix(target, "pictures/") {
		return "/" + target
	}
	base, plain := "/", target
	if rest, ok := strings.CutPrefix(target, "tr/"); ok {
		base, plain = "/tr/", rest
	}
	if plain == "README.md" {
		return base
	}
	for _, d := range documents {
		if d.File == plain {
			return base + d.Slug + "/" + anchor
		}
	}
	return source + target + anchor
}
