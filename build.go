package main

import (
	"bytes"
	"fmt"
	"html/template"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	texttemplate "text/template"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

const outDir = "build"
const siteURL = "https://viniciuscestari.dev"

type Post struct {
	Slug     string
	Title    string
	Date     string
	Cover    string
	CoverW   int
	CoverH   int
	Body     template.HTML
	TOC      template.HTML
	Released bool
}

type Page struct {
	Title string
	Body  template.HTML
}

const postTmpl = `<!doctype html>
<html lang="en">

<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}} - Vinicius Cestari</title>
{{- if .Cover}}
  <meta property="og:image" content="` + siteURL + `{{.Cover}}">
  <meta name="twitter:card" content="summary_large_image">
{{- end}}
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=IM+Fell+English:ital@1&display=swap">
  <link rel="stylesheet" href="/style.css">
  <script>
    ":( this breaks the no JavaScript promise, but it is for a good cause";
    var theme = localStorage.getItem("theme") || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
    document.documentElement.dataset.theme = theme;
    function toggleTheme() {
      theme = theme === "dark" ? "light" : "dark";
      document.documentElement.dataset.theme = theme;
      localStorage.setItem("theme", theme);
    }
  </script>
  <link rel="stylesheet" href="/syntax.css">
</head>

<body>

  <header class="site">
    <a class="title" href="/">Vinicius Cestari</a>
    <nav>
      <a href="/about">about</a>
      <a href="https://github.com/ViniciusCestarii" target="_blank" rel="noopener">github</a>
      <button class="theme-toggle" type="button" onclick="toggleTheme()" aria-label="Toggle dark mode">
        <svg class="icon-sun" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 1.5L13.8 5.4L17.2 2.9L16.8 7.2L21.1 6.8L18.6 10.2L22.5 12L18.6 13.8L21.1 17.2L16.8 16.8L17.2 21.1L13.8 18.6L12 22.5L10.2 18.6L6.8 21.1L7.2 16.8L2.9 17.3L5.4 13.8L1.5 12L5.4 10.2L2.9 6.7L7.2 7.2L6.7 2.9L10.2 5.4Z"/><circle cx="12" cy="12" r="4.2"/></svg>
        <svg class="icon-moon" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 2.5A9.5 9.5 0 1 0 21.5 16A7.5 7.5 0 0 1 14 2.5Z"/><path d="M19 4.5v4M17 6.5h4"/></svg>
      </button>
    </nav>
  </header>

  <main>
    <article>
      <header>
        <h1>{{.Title}}</h1>
        <time datetime="{{.Date}}">{{.Date}}</time>
      </header>
{{- if .Cover}}
      <img class="cover" src="{{.Cover}}" alt="" width="{{.CoverW}}" height="{{.CoverH}}">
{{- end}}

{{.TOC}}
{{.Body}}
      <p><a href="/">← back</a></p>
    </article>
  </main>

</body>

</html>
`

const pageTmpl = `<!doctype html>
<html lang="en">

<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}} - Vinicius Cestari</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=IM+Fell+English:ital@1&display=swap">
  <link rel="stylesheet" href="style.css">
  <script>
    ":( this breaks the no JavaScript promise, but it is for a good cause: remembering your light or dark choice";
    var theme = localStorage.getItem("theme") || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
    document.documentElement.dataset.theme = theme;
    function toggleTheme() {
      theme = theme === "dark" ? "light" : "dark";
      document.documentElement.dataset.theme = theme;
      localStorage.setItem("theme", theme);
    }
  </script>
</head>

<body>

  <header class="site">
    <a class="title" href="/">Vinicius Cestari</a>
    <nav>
      <a href="/about">about</a>
      <a href="https://github.com/ViniciusCestarii" target="_blank" rel="noopener">github</a>
      <button class="theme-toggle" type="button" onclick="toggleTheme()" aria-label="Toggle dark mode">
        <svg class="icon-sun" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 1.5L13.8 5.4L17.2 2.9L16.8 7.2L21.1 6.8L18.6 10.2L22.5 12L18.6 13.8L21.1 17.2L16.8 16.8L17.2 21.1L13.8 18.6L12 22.5L10.2 18.6L6.8 21.1L7.2 16.8L2.9 17.3L5.4 13.8L1.5 12L5.4 10.2L2.9 6.7L7.2 7.2L6.7 2.9L10.2 5.4Z"/><circle cx="12" cy="12" r="4.2"/></svg>
        <svg class="icon-moon" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 2.5A9.5 9.5 0 1 0 21.5 16A7.5 7.5 0 0 1 14 2.5Z"/><path d="M19 4.5v4M17 6.5h4"/></svg>
      </button>
    </nav>
  </header>

  <main>
{{.Body}}
  </main>

</body>

</html>
`

const indexTmpl = `<!doctype html>
<html lang="en">

<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Vinicius Cestari</title>
  <meta name="description" content="Notes on Bitcoin, systems programming, and things I'm studying.">
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=IM+Fell+English:ital@1&display=swap">
  <link rel="stylesheet" href="style.css">
  <script>
    ":( this breaks the no JavaScript promise, but it is for a good cause: remembering your light or dark choice";
    var theme = localStorage.getItem("theme") || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
    document.documentElement.dataset.theme = theme;
    function toggleTheme() {
      theme = theme === "dark" ? "light" : "dark";
      document.documentElement.dataset.theme = theme;
      localStorage.setItem("theme", theme);
    }
  </script>
  <link rel="alternate" type="application/rss+xml" title="Vinicius Cestari" href="/rss.xml">
</head>

<body>

  <header class="site">
    <a class="title" href="/">Vinicius Cestari</a>
    <nav>
      <a href="/about">about</a>
      <a href="https://github.com/ViniciusCestarii" target="_blank" rel="noopener">github</a>
      <button class="theme-toggle" type="button" onclick="toggleTheme()" aria-label="Toggle dark mode">
        <svg class="icon-sun" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 1.5L13.8 5.4L17.2 2.9L16.8 7.2L21.1 6.8L18.6 10.2L22.5 12L18.6 13.8L21.1 17.2L16.8 16.8L17.2 21.1L13.8 18.6L12 22.5L10.2 18.6L6.8 21.1L7.2 16.8L2.9 17.3L5.4 13.8L1.5 12L5.4 10.2L2.9 6.7L7.2 7.2L6.7 2.9L10.2 5.4Z"/><circle cx="12" cy="12" r="4.2"/></svg>
        <svg class="icon-moon" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 2.5A9.5 9.5 0 1 0 21.5 16A7.5 7.5 0 0 1 14 2.5Z"/><path d="M19 4.5v4M17 6.5h4"/></svg>
      </button>
    </nav>
  </header>

  <main>
    <p>Notes on what I'm studying. Mostly Bitcoin, systems, and protocols.</p>

    <h2>Posts</h2>
    <ul class="posts">
{{- range .}}
      <li>
        <a href="posts/{{.Slug}}">
          <span class="post-head">
            <span>{{.Title}}</span>
            <time datetime="{{.Date}}">{{.Date}}</time>
          </span>
{{- if .Cover}}
          <img class="thumb" src="{{.Cover}}" alt="" width="{{.CoverW}}" height="{{.CoverH}}" loading="lazy">
{{- end}}
        </a>
      </li>
{{- end}}
    </ul>
  </main>

</body>

</html>
`

const sitemapTmpl = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>` + siteURL + `/</loc><priority>1.0</priority></url>
  <url><loc>` + siteURL + `/about</loc><priority>0.5</priority></url>
{{- range .}}
  <url>
    <loc>` + siteURL + `/posts/{{.Slug}}</loc>
    <lastmod>{{.Date}}</lastmod>
    <priority>0.8</priority>
  </url>
{{- end}}
</urlset>
`

const rssTmpl = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Vinicius Cestari</title>
    <link>` + siteURL + `</link>
    <description>Notes on Bitcoin, systems programming, and things I'm studying.</description>
{{- range .}}
    <item>
      <title>{{.Title}}</title>
      <link>` + siteURL + `/posts/{{.Slug}}</link>
      <pubDate>{{.Date}}</pubDate>
      <guid>` + siteURL + `/posts/{{.Slug}}</guid>
    </item>
{{- end}}
  </channel>
</rss>
`

func main() {
	if err := os.RemoveAll(outDir); err != nil {
		log.Fatal(err)
	}
	mustMkdir(outDir)
	mustMkdir(filepath.Join(outDir, "posts"))

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)

	// Posts
	postFiles, err := filepath.Glob("content/posts/*.md")
	if err != nil {
		log.Fatal(err)
	}
	var posts []Post
	for _, f := range postFiles {
		p, err := loadPost(f, md)
		if err != nil {
			log.Fatalf("%s: %v", f, err)
		}
		if !p.Released {
			fmt.Println("skipped (unreleased)", f)
			continue
		}
		posts = append(posts, p)
	}
	sort.Slice(posts, func(i, j int) bool { return posts[i].Date > posts[j].Date })

	postT := template.Must(template.New("post").Parse(postTmpl))
	for _, p := range posts {
		out := filepath.Join(outDir, "posts", p.Slug+".html")
		writeTemplate(out, postT, p)
	}

	// Pages (everything in content/*.md)
	pageFiles, err := filepath.Glob("content/*.md")
	if err != nil {
		log.Fatal(err)
	}
	pageT := template.Must(template.New("page").Parse(pageTmpl))
	for _, f := range pageFiles {
		page, slug, err := loadPage(f, md)
		if err != nil {
			log.Fatalf("%s: %v", f, err)
		}
		out := filepath.Join(outDir, slug+".html")
		writeTemplate(out, pageT, page)
	}

	// Index
	idxT := template.Must(template.New("index").Parse(indexTmpl))
	writeTemplate(filepath.Join(outDir, "index.html"), idxT, posts)

	// RSS
	rssT := texttemplate.Must(texttemplate.New("rss").Parse(rssTmpl))
	writeTextTemplate(filepath.Join(outDir, "rss.xml"), rssT, posts)

	// Sitemap
	sitemapT := texttemplate.Must(texttemplate.New("sitemap").Parse(sitemapTmpl))
	writeTextTemplate(filepath.Join(outDir, "sitemap.xml"), sitemapT, posts)

	// Static assets
	if err := copyTree("static", outDir); err != nil {
		log.Fatal(err)
	}
}

func loadPost(path string, md goldmark.Markdown) (Post, error) {
	meta, body, err := readMd(path, md)
	if err != nil {
		return Post{}, err
	}
	slug := strings.TrimSuffix(filepath.Base(path), ".md")
	var toc template.HTML
	if meta["toc"] == "true" {
		toc = buildTOC(string(body))
	}
	body = addHeadingAnchors(body)
	body = addExternalLinkAttrs(body)
	released, err := parseBool(meta["released"], true)
	if err != nil {
		return Post{}, fmt.Errorf("released: %w", err)
	}
	cover, w, h, err := findCover(slug, meta["cover"])
	if err != nil {
		return Post{}, fmt.Errorf("cover: %w", err)
	}
	return Post{
		Slug: slug, Title: meta["title"], Date: meta["date"],
		Cover: cover, CoverW: w, CoverH: h,
		Body: body, TOC: toc, Released: released,
	}, nil
}

// findCover resolves a post's cover image. An explicit `cover:` frontmatter
// value is a path under static/; otherwise we look for static/images/covers/<slug>.*.
// Returns an empty path when the post has no cover.
func findCover(slug, declared string) (string, int, int, error) {
	var path string
	if declared != "" {
		path = filepath.Join("static", strings.TrimPrefix(declared, "/"))
		if _, err := os.Stat(path); err != nil {
			return "", 0, 0, err
		}
	} else {
		matches, err := filepath.Glob(filepath.Join("static", "images", "covers", slug+".*"))
		if err != nil {
			return "", 0, 0, err
		}
		if len(matches) == 0 {
			return "", 0, 0, nil
		}
		if len(matches) > 1 {
			return "", 0, 0, fmt.Errorf("ambiguous, %d candidates: %v", len(matches), matches)
		}
		path = matches[0]
	}

	f, err := os.Open(path)
	if err != nil {
		return "", 0, 0, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return "", 0, 0, fmt.Errorf("%s: %w", path, err)
	}

	rel, err := filepath.Rel("static", path)
	if err != nil {
		return "", 0, 0, err
	}
	return "/" + filepath.ToSlash(rel), cfg.Width, cfg.Height, nil
}

func parseBool(v string, def bool) (bool, error) {
	switch v {
	case "":
		return def, nil
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, fmt.Errorf("want true or false, got %q", v)
}

func addHeadingAnchors(body template.HTML) template.HTML {
	return template.HTML(headingRe.ReplaceAllStringFunc(string(body), func(s string) string {
		m := headingRe.FindStringSubmatch(s)
		level, id, inner := m[1], m[2], m[3]
		return fmt.Sprintf(`<h%s id="%s">%s <a class="anchor" href="#%s" aria-label="Link to this section">#</a></h%s>`, level, id, inner, id, level)
	}))
}

func addExternalLinkAttrs(body template.HTML) template.HTML {
	return template.HTML(strings.ReplaceAll(string(body), `<a href="http`, `<a target="_blank" rel="noopener noreferrer" href="http`))
}

var headingRe = regexp.MustCompile(`(?s)<h([2-6]) id="([^"]+)">(.*?)</h[2-6]>`)
var tagRe = regexp.MustCompile(`<[^>]+>`)

func buildTOC(html string) template.HTML {
	matches := headingRe.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<details class="toc"><summary>Table of Contents</summary><ul>`)
	depth := 1
	prev := int(matches[0][1][0] - '0')
	for i, m := range matches {
		level := int(m[1][0] - '0')
		id := m[2]
		text := strings.TrimSpace(tagRe.ReplaceAllString(m[3], ""))
		if i > 0 {
			switch {
			case level > prev:
				for j := 0; j < level-prev; j++ {
					b.WriteString("<ul>")
					depth++
				}
			case level < prev:
				for j := 0; j < prev-level; j++ {
					b.WriteString("</li></ul>")
					depth--
				}
				b.WriteString("</li>")
			default:
				b.WriteString("</li>")
			}
		}
		fmt.Fprintf(&b, `<li><a href="#%s">%s</a>`, id, template.HTMLEscapeString(text))
		prev = level
	}
	for j := 0; j < depth; j++ {
		b.WriteString("</li></ul>")
	}
	b.WriteString("</details>")
	return template.HTML(b.String())
}

func loadPage(path string, md goldmark.Markdown) (Page, string, error) {
	meta, body, err := readMd(path, md)
	if err != nil {
		return Page{}, "", err
	}
	slug := strings.TrimSuffix(filepath.Base(path), ".md")
	body = addExternalLinkAttrs(body)
	return Page{Title: meta["title"], Body: body}, slug, nil
}

func readMd(path string, md goldmark.Markdown) (map[string]string, template.HTML, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	meta, body, err := splitFrontmatter(raw)
	if err != nil {
		return nil, "", err
	}
	var rendered bytes.Buffer
	if err := md.Convert(body, &rendered); err != nil {
		return nil, "", err
	}
	return meta, template.HTML(rendered.String()), nil
}

func splitFrontmatter(raw []byte) (map[string]string, []byte, error) {
	if !bytes.HasPrefix(raw, []byte("---\n")) {
		return nil, nil, fmt.Errorf("missing frontmatter")
	}
	rest := raw[4:]
	end := bytes.Index(rest, []byte("\n---\n"))
	if end < 0 {
		return nil, nil, fmt.Errorf("unterminated frontmatter")
	}
	head := rest[:end]
	body := rest[end+5:]

	meta := map[string]string{}
	for _, line := range strings.Split(string(head), "\n") {
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return nil, nil, fmt.Errorf("bad frontmatter line: %q", line)
		}
		meta[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return meta, body, nil
}

func writeTextTemplate(path string, t *texttemplate.Template, data any) {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", path)
}

func writeTemplate(path string, t *template.Template, data any) {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", path)
}

func mustMkdir(p string) {
	if err := os.MkdirAll(p, 0755); err != nil {
		log.Fatal(err)
	}
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		if _, err := io.Copy(out, in); err != nil {
			return err
		}
		fmt.Println("wrote", target)
		return nil
	})
}
