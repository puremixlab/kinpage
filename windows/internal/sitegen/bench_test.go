package sitegen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"windows/internal/buildcache"
	"windows/internal/store"
)

func BenchmarkTemplatedSite(b *testing.B) {
	template := b.TempDir()
	if err := os.Mkdir(filepath.Join(template, "templates"), 0700); err != nil {
		b.Fatal(err)
	}
	for name, text := range map[string]string{
		"template.json":        `{"name":"Benchmark","generateIndexPagination":true,"idealItemsPerPage":20}`,
		"templates/base.html":  `<html><head></head><body><header>{{ planet.name }}</header>{% block content %}{% endblock %}</body></html>`,
		"templates/index.html": `{% extends "base.html" %}{% block content %}{% for post in articles %}<article>{{ post.title }}{{ post.contentRendered|safe }}</article>{% endfor %}{% endblock %}`,
		"templates/blog.html":  `{% extends "base.html" %}{% block content %}<article>{{ article.title }}{{ content_html|safe }}</article>{% endblock %}`,
	} {
		if err := os.WriteFile(filepath.Join(template, name), []byte(text), 0600); err != nil {
			b.Fatal(err)
		}
	}
	for _, count := range []int{50, 200, 500} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			site := store.Site{ID: "bench", Name: "Benchmark Site", Created: time.Unix(1, 0)}
			articles := make([]store.Article, count)
			for i := range articles {
				id := fmt.Sprintf("post-%d", i)
				articles[i] = store.Article{ID: id, SiteID: site.ID, Title: id, Created: site.Created.Add(time.Duration(i) * time.Second),
					Content: "## " + id + "\n\n" + strings.Repeat("A synthetic **paragraph** with [a link](https://example.invalid).\n\n", 16)}
			}
			b.Run("Cold", func(b *testing.B) {
				out := filepath.Join(b.TempDir(), "site")
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if err := RenderWithTemplate(out, site, articles, template); err != nil {
						b.Fatal(err)
					}
					b.StopTimer()
					if err := os.RemoveAll(out); err != nil {
						b.Fatal(err)
					}
					b.StartTimer()
				}
			})
			b.Run("OneChangedArticle", func(b *testing.B) {
				cache := buildcache.Open(b.TempDir(), "benchmark")
				out := filepath.Join(b.TempDir(), "site")
				if err := RenderPublication(out, site, articles, template, cache); err != nil {
					b.Fatal(err)
				}
				if err := os.RemoveAll(out); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					articles[0].Title = fmt.Sprintf("Edited %d", i)
					if err := RenderPublication(out, site, articles, template, cache); err != nil {
						b.Fatal(err)
					}
					b.StopTimer()
					if err := os.RemoveAll(out); err != nil {
						b.Fatal(err)
					}
					b.StartTimer()
				}
			})
			b.Run("IndexOnly", func(b *testing.B) {
				out := b.TempDir()
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if err := RenderIndexOnly(out, site, articles, template); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
