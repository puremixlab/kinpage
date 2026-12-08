package sitegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"windows/internal/store"
)

func TestRenderIndexOnlyUpdatesHomepageWithoutRewritingPosts(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	site := store.Site{ID: "s1", Name: "Quick Site", About: "Updated About", Created: now}
	articles := []store.Article{
		{ID: "POST-1", SiteID: "s1", Title: "Post One", Content: "Body", Created: now, Modified: now},
	}
	if err := RenderIndexOnly(dir, site, articles, ""); err != nil {
		t.Fatal(err)
	}
	idx, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(idx), "Quick Site") || !strings.Contains(string(idx), "Post One") {
		t.Fatalf("expected rendered index.html to contain site & post, got %s", string(idx))
	}
	if _, err := os.Stat(filepath.Join(dir, "POST-1", "index.html")); !os.IsNotExist(err) {
		t.Fatal("RenderIndexOnly should not create individual post directories")
	}
}

func TestRenderIndexOnlyWithTemplateUpdatesPaginationAndPreservesArticles(t *testing.T) {
	templateDir := t.TempDir()
	for _, name := range []string{"templates", "assets"} {
		if err := os.Mkdir(filepath.Join(templateDir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range map[string]string{
		"template.json":        `{"name":"Sepia","generateIndexPagination":true,"idealItemsPerPage":1}`,
		"templates/index.html": `{% for article in articles %}{{ article.title }} {{ article.contentRendered|safe }}{% endfor %}`,
		"templates/blog.html":  `{{ article.title }} {{ content_html|safe }}`,
		"assets/style.css":     `body { color: black }`,
		"assets/obsolete.css":  `body { color: teal }`,
	} {
		if err := os.WriteFile(filepath.Join(templateDir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	site := store.Site{ID: "s1", Name: "Quick Site", Created: now}
	articles := []store.Article{
		{ID: "POST-1", SiteID: site.ID, Title: "Newer", Content: "First body", Created: now, Modified: now},
		{ID: "POST-2", SiteID: site.ID, Title: "Older", Content: "Second body", Created: now.Add(-time.Hour), Modified: now},
	}
	if err := RenderWithTemplate(dir, site, articles, templateDir); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	preserved := map[string]string{}
	for _, name := range []string{"POST-1/index.html", "POST-1/article.json", "assets/style.css", "planet.json", "rss.xml", "templateSettings.json"} {
		preserved[name] = read(name)
	}
	articles[0].Title, articles[0].Content = "Updated newer", "**Updated body**"
	articles[1].Title = "Updated older"
	if err := RenderIndexOnly(dir, site, articles, templateDir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "page1.html"} {
		if html := read(name); !strings.Contains(html, "Updated newer") || !strings.Contains(html, "<strong>Updated body</strong>") {
			t.Fatalf("%s did not show the updated article: %s", name, html)
		}
	}
	if html := read("page2.html"); !strings.Contains(html, "Updated older") {
		t.Fatalf("page2.html did not show the updated article: %s", html)
	}
	for name, want := range preserved {
		if got := read(name); got != want {
			t.Errorf("%s changed during a homepage rebuild", name)
		}
	}

	const newStyle = `body { color: white }`
	if err := os.WriteFile(filepath.Join(templateDir, "assets", "style.css"), []byte(newStyle), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(templateDir, "assets", "obsolete.css")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.html"), []byte("Notes"), 0600); err != nil {
		t.Fatal(err)
	}
	site.TemplateSettings = map[string]string{"highlightColor": "#445566"}
	if err := RenderIndexOnly(dir, site, articles[:1], templateDir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"page2.html", "assets/obsolete.css"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("obsolete generated file %s still exists: %v", name, err)
		}
	}
	if got := read("assets/style.css"); got != newStyle {
		t.Errorf("stylesheet contains old content: %s", got)
	}
	if got := read("templateSettings.json"); !strings.Contains(got, "#445566") {
		t.Errorf("settings do not contain the new highlight color: %s", got)
	}
	if read("notes.html") != "Notes" || read("POST-1/index.html") != preserved["POST-1/index.html"] {
		t.Error("unrelated page or article changed during a homepage rebuild")
	}

	dir = t.TempDir()
	if err := RenderIndexOnly(dir, site, articles, templateDir); err != nil {
		t.Fatal(err)
	}
	if got := read("assets/style.css"); got != newStyle {
		t.Fatalf("first rebuild did not stage the template stylesheet: %s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "POST-1")); !os.IsNotExist(err) {
		t.Fatalf("first rebuild created a post directory: %v", err)
	}
}
