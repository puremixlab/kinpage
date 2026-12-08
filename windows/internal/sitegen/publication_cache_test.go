package sitegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"windows/internal/buildcache"
	"windows/internal/store"
)

func TestPublicationCacheInvalidatesStaticIncludesAndArticleLists(t *testing.T) {
	template := t.TempDir()
	if err := os.Mkdir(filepath.Join(template, "templates"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(template, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("template.json", `{"name":"Fixture"}`)
	write("templates/index.html", `<html><head></head><body>{{ planet.name }}</body></html>`)
	write("templates/blog.html", `<html><head></head><body>{{ article.title }}{% include "sidebar.html" %}</body></html>`)
	write("templates/sidebar.html", `<aside>Before {% for item in articles %}{{ item.title }} {% endfor %}</aside>`)
	cache := buildcache.Open(t.TempDir(), "test")
	site := store.Site{ID: "test", Name: "Test"}
	articles := []store.Article{
		{ID: "alpha", SiteID: site.ID, Title: "Keep", Content: "**Body**"},
		{ID: "beta", SiteID: site.ID, Title: "Original", Content: "Other body"},
	}
	build := func(cache *buildcache.Cache) string {
		t.Helper()
		dir := t.TempDir()
		if err := RenderPublication(dir, site, articles, template, cache); err != nil {
			t.Fatal(err)
		}
		page, err := os.ReadFile(filepath.Join(dir, "alpha", "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		return string(page)
	}
	if page := build(cache); !strings.Contains(page, "Before Keep Original") {
		t.Fatalf("wrong initial article page: %s", page)
	}
	articles[1].Title = "Changed"
	if page := build(cache); page != build(nil) || !strings.Contains(page, "Before Keep Changed") {
		t.Fatalf("the article list in the included template was stale: %s", page)
	}
	write("templates/sidebar.html", `<aside>After {% for item in articles %}{{ item.title }} {% endfor %}</aside>`)
	if page := build(cache); page != build(nil) || !strings.Contains(page, "After Keep Changed") {
		t.Fatalf("the article page did not pick up the included template change: %s", page)
	}
}
