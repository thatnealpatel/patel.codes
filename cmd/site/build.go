package main

import (
	"bytes"
	"embed"
	"html/template"
	"strings"

	"patel.codes/render"
)

var (
	//go:embed templates/*.html
	templateFS embed.FS
	templates  = template.Must(template.ParseFS(templateFS, "templates/*.html"))

	//go:embed templates/site.css
	siteCSS string
)

// siteStylesheet appends the site layout
// to the render document styles.
func siteStylesheet() []byte {
	return []byte(string(render.Stylesheet()) + "\n" + siteCSS)
}

type pageMeta struct {
	Title    string
	Path     string
	Previous *articleEntry
}

// Path returns the article's root-relative path.
func (a articleEntry) Path() string {
	return "/" + articleOutputPath(a.file)
}

// TitleHTML renders the title's inline Markdown without a
// wrapping paragraph.
func (a articleEntry) TitleHTML() (template.HTML, error) {
	html, err := render.Render(strings.TrimSpace(a.title))
	if err != nil {
		return "", err
	}
	title := strings.TrimPrefix(string(html), "<p>")
	return template.HTML(strings.TrimSuffix(title, "</p>\n")), nil
}

func buildPage(src []byte, meta pageMeta) ([]byte, error) {
	body, err := render.Render(string(src))
	if err != nil {
		return nil, err
	}

	bodyHTML := string(body)

	// One-time exception: the disclosure post explains the shadowing
	// style itself, so the auto-injected notice would be redundant.
	skipNotice := meta.Path == "/words/patel-codes-llm-disclosure.html"
	bodyHTML = processGenSections(bodyHTML, skipNotice)

	isPost := meta.Path != "/"
	if isPost {
		bodyHTML = strings.Replace(bodyHTML, "</p>", ` <span class="home">[<a href="/">home</a>]</span></p>`, 1)
	}

	var buf bytes.Buffer
	err = templates.ExecuteTemplate(&buf, "page.html", struct {
		pageMeta
		Body   template.HTML
		IsPost bool
	}{
		pageMeta: meta,
		Body:     template.HTML(bodyHTML),
		IsPost:   isPost,
	})
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func processGenSections(body string, skipNotice bool) string {
	const open = "<p>:::gen</p>"
	const close = "<p>:::</p>"

	if !strings.Contains(body, open) {
		return body
	}

	var out strings.Builder
	rest := body
	for {
		i := strings.Index(rest, open)
		if i < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:i])
		rest = rest[i+len(open):]
		if len(rest) > 0 && rest[0] == '\n' {
			rest = rest[1:]
		}

		j := strings.Index(rest, close)
		if j < 0 {
			out.WriteString("<div class=\"gen\">\n")
			out.WriteString(rest)
			out.WriteString("</div>\n")
			rest = ""
			break
		}

		out.WriteString("<div class=\"gen\">\n")
		out.WriteString(rest[:j])
		out.WriteString("</div>\n")
		rest = rest[j+len(close):]
		if len(rest) > 0 && rest[0] == '\n' {
			rest = rest[1:]
		}
	}

	result := out.String()
	if skipNotice {
		return result
	}
	genIdx := strings.Index(result, "<div class=\"gen\">")
	pIdx := strings.Index(result, "</p>")
	if pIdx >= 0 && pIdx < genIdx {
		at := pIdx + len("</p>")
		if at < len(result) && result[at] == '\n' {
			at++
		}
		const notice = "<p class=\"gen-notice\">This page contains <a href=\"/words/patel-codes-llm-disclosure.html\">generated content</a> delineated using <span class=\"gen-inline\">this shadowing style</span>.</p>\n"
		result = result[:at] + notice + result[at:]
	}

	return result
}

func buildGalleryWall(g gallery) (string, error) {
	var buf bytes.Buffer
	err := templates.ExecuteTemplate(&buf, "gallery.html", g)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
