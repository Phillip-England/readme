package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

type pageData struct {
	Title        string
	Content      template.HTML
	HighlightCSS template.CSS
	MetaHTML     template.HTML
}

var pageTemplate = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  {{.MetaHTML}}
  <title>{{.Title}}</title>
  <style>
    :root {
      color-scheme: dark;
      --bg: #0b0b0f;
      --bg-alt: #14141b;
      --fg: #e6e6ef;
      --fg-muted: #b8b8c8;
      --border: #44475a;
      --accent: #bd93f9;
      --link: #8be9fd;
      --code-bg: #1a1b26;
      --blockquote: #1a1b26;
    }
    body {
      margin: 0;
      font-family: "Alegreya Sans", "Trebuchet MS", Arial, sans-serif;
      background: var(--bg);
      color: var(--fg);
      line-height: 1.65;
    }
    .wrap {
      max-width: 900px;
      margin: 0 auto;
      padding: 48px 24px 72px;
    }
    h1, h2, h3, h4, h5, h6 {
      font-family: "Alegreya", "Georgia", serif;
      letter-spacing: 0.3px;
      margin-top: 2.2rem;
      margin-bottom: 0.6rem;
    }
    h1 { font-size: 2.2rem; }
    h2 { font-size: 1.7rem; }
    h3 { font-size: 1.35rem; }
    p { margin: 0 0 1rem; color: var(--fg-muted); }
    code, pre {
      font-family: "SFMono-Regular", Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
      font-size: 0.95em;
    }
    pre {
      padding: 18px;
      border-radius: 8px;
      overflow: auto;
      border: 1px solid var(--border);
    }
    code {
      background: var(--code-bg);
      padding: 0.15em 0.35em;
      border-radius: 4px;
      color: var(--fg);
    }
    pre code {
      background: transparent;
      padding: 0;
      color: inherit;
    }
    blockquote {
      margin: 1rem 0;
      padding: 0.25rem 1rem;
      border-left: 4px solid var(--accent);
      background: var(--blockquote);
      color: var(--fg-muted);
    }
    table {
      border-collapse: collapse;
      width: 100%;
      margin: 1.2rem 0;
      font-size: 0.95rem;
    }
    th, td {
      border: 1px solid var(--border);
      padding: 8px 10px;
      text-align: left;
    }
    th { background: var(--bg-alt); color: var(--fg); }
    a { color: var(--link); }
    hr { border: none; border-top: 1px solid var(--border); margin: 2rem 0; }
    img { max-width: 100%; height: auto; }
    @media (max-width: 600px) {
      .wrap { padding: 32px 16px 48px; }
      h1 { font-size: 1.8rem; }
    }
  </style>
  <style>
    {{.HighlightCSS}}
  </style>
</head>
<body>
  <main class="wrap">
    {{.Content}}
  </main>
</body>
</html>`))

func renderMetaHTML(metaMap map[string]any) string {
	if len(metaMap) == 0 {
		return ""
	}
	var out strings.Builder
	for key, value := range metaMap {
		if !strings.HasPrefix(key, "meta") {
			continue
		}
		out.WriteString(fmt.Sprintf("<meta name='%s' content='%v'>\n", key, value))
	}
	return out.String()
}

func main() {
	filePath := flag.String("file", "README.md", "Path to README.md")
	addr := flag.String("addr", ":0", "Address to listen on (e.g. :0, :8080, or 127.0.0.1:8080)")
	flag.Parse()

	absPath, err := filepath.Abs(*filePath)
	if err != nil {
		log.Fatalf("resolve path: %v", err)
	}

	mdBytes, err := os.ReadFile(absPath)
	if err != nil {
		log.Fatalf("read file: %v", err)
	}

	theme := "dracula"
	var highlightCSS bytes.Buffer
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			meta.Meta,
			highlighting.NewHighlighting(
				highlighting.WithStyle(theme),
				highlighting.WithCSSWriter(&highlightCSS),
				highlighting.WithFormatOptions(
					chromahtml.WithClasses(true),
					chromahtml.WithLineNumbers(true),
				),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithAttribute(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
			html.WithUnsafe(),
		),
	)

	var buf bytes.Buffer
	context := parser.NewContext()
	if err := md.Convert(mdBytes, &buf, parser.WithContext(context)); err != nil {
		log.Fatalf("render markdown: %v", err)
	}

	metaHTML := renderMetaHTML(meta.Get(context))
	title := filepath.Base(absPath)
	var page bytes.Buffer
	if err := pageTemplate.Execute(&page, pageData{
		Title:        title,
		Content:      template.HTML(buf.String()),
		HighlightCSS: template.CSS(highlightCSS.String()),
		MetaHTML:     template.HTML(metaHTML),
	}); err != nil {
		log.Fatalf("render page: %v", err)
	}

	htmlBytes := page.Bytes()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(htmlBytes)
	})

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	url := buildURL(listener.Addr().String())
	fmt.Printf("Serving %s at %s\n", absPath, url)
	go openBrowser(url)

	server := &http.Server{Handler: nil}
	log.Fatal(server.Serve(listener))
}

func buildURL(addr string) string {
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}
	host := addr
	if strings.HasPrefix(addr, ":") {
		host = "localhost" + addr
	}
	host = strings.ReplaceAll(host, "0.0.0.0", "localhost")
	host = strings.ReplaceAll(host, "[::]", "localhost")
	return "http://" + host
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
