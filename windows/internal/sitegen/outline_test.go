package sitegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"windows/internal/store"
)

func TestArticleOutlineInjectedIntoDefaultAndTemplatePages(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	site := store.Site{ID: "site-1", Name: "Kinpage", About: "Notes"}
	art := store.Article{
		ID:       "art-1",
		SiteID:   "site-1",
		Title:    "邻页站点发布与访问机制 <script>x</script>",
		Content:  "## 1. 访问解析链路\n\n内容段落。\n\n### ENS 链上记录\n\n更多内容。",
		Created:  now,
		Modified: now,
	}

	// 1. Default template Render.
	defaultDir := t.TempDir()
	if err := Render(defaultDir, site, []store.Article{art}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	postBytes, err := os.ReadFile(filepath.Join(defaultDir, "art-1", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	postHTML := string(postBytes)
	for _, want := range []string{
		`id="kp-outline-actions"`,
		`id="kp-outline-card"`,
		`id="kp-outline-fill"`,
		`id="kp-outline-pct"`,
		`1 分钟阅读`,
		`&lt;script&gt;x&lt;/script&gt;`,
	} {
		if !strings.Contains(postHTML, want) {
			t.Errorf("default post HTML missing %q", want)
		}
	}
	if strings.Contains(postHTML, `<div class="kp-outline-title">邻页站点发布与访问机制 <script>`) {
		t.Fatal("unescaped title rendered in outline card")
	}

	// Homepage should NOT include the article outline widget.
	indexBytes, err := os.ReadFile(filepath.Join(defaultDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(indexBytes), `id="kp-outline-card"`) {
		t.Fatal("homepage should not contain article outline widget")
	}

	// 2. Custom / builtin template RenderWithTemplate.
	tplDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tplDir, "templates"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tplDir, "template.json"), []byte(`{"name":"Minimal","author":"test","version":"1.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tplDir, "templates", "index.html"), []byte(`<!doctype html><html><body><h1>{{ planet.name }}</h1></body></html>`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tplDir, "templates", "blog.html"), []byte(`<!doctype html><html><body><article><h1>{{ article.title }}</h1>{{ content_html }}</article></body></html>`), 0600); err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	if err := RenderWithTemplate(outDir, site, []store.Article{art}, tplDir); err != nil {
		t.Fatalf("RenderWithTemplate: %v", err)
	}
	tplPostBytes, err := os.ReadFile(filepath.Join(outDir, "art-1", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tplPostBytes), `id="kp-outline-card"`) || !strings.Contains(string(tplPostBytes), `id="kp-outline-actions"`) {
		t.Fatal("template blog.html missing outline widget")
	}
}
