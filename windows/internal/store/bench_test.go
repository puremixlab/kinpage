package store

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"windows/internal/feeds"
)

func BenchmarkLibrary(b *testing.B) {
	for _, size := range []int{5, 30} {
		b.Run(fmt.Sprintf("%dMiB", size), func(b *testing.B) {
			db, err := Open(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			const siteID, articleID, address = "bench-site", "post-0", "https://example.invalid/feed/0"
			now := time.Unix(1, 0)
			text := "去中心化存储与订阅更新. Local search, publication and Kubo. "
			body := strings.Repeat(text, size*(1<<20)/(1500*len(text)))
			next := db.data
			next.Sites = []Site{{ID: siteID, Name: "Benchmark Site", Created: now}}
			for i := range 500 {
				next.Articles = append(next.Articles, Article{ID: fmt.Sprintf("post-%d", i), SiteID: siteID,
					Title: fmt.Sprintf("Article %d", i), Content: body, Created: now})
			}
			for i := range 20 {
				sub := Subscription{URL: fmt.Sprintf("https://example.invalid/feed/%d", i)}
				for j := range 50 {
					sub.Feed.Items = append(sub.Feed.Items, feeds.Item{ID: fmt.Sprintf("item-%d", j), Content: body})
				}
				next.Subscriptions = append(next.Subscriptions, sub)
			}
			if err := db.write(next); err != nil {
				b.Fatal(err)
			}
			b.Run("ReadState", func(b *testing.B) {
				b.ReportAllocs()
				for i := range b.N {
					if err := db.SetSubscriptionRead(address, "item-0", i%2 == 0); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("SaveArticle", func(b *testing.B) {
				b.ReportAllocs()
				for i := range b.N {
					if _, err := db.SaveArticle(siteID, articleID, "Article", fmt.Sprintf("%s Revision %d", body, i)); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Search", func(b *testing.B) {
				query := "去中心化 Kubo"
				_, _ = db.SearchArticles(query)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if _, err := db.SearchArticles(query); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Related", func(b *testing.B) {
				_, _ = db.RelatedArticles(siteID, articleID, "", "", 5)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if _, err := db.RelatedArticles(siteID, articleID, "", "", 5); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("ListArticles", func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					if _, err := db.ListArticles(siteID); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
