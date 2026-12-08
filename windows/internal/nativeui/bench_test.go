package nativeui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/feeds"
	"windows/internal/store"
)

func BenchmarkSubscriptionList(b *testing.B) {
	const address = "https://example.invalid/feed"
	for _, count := range []int{200, 1000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			published := time.Now().Format(time.RFC3339)
			body := strings.Repeat("<p>Synthetic <strong>article content</strong> for the subscription list.</p>", 10)
			items := make([]feeds.Item, count)
			for i := range items {
				id := fmt.Sprintf("item-%d", i)
				items[i] = feeds.Item{ID: id, Title: id, Content: id + body, Published: published}
			}
			app := New(&fakeBackend{subscriptions: []store.Subscription{{URL: address, Feed: feeds.Feed{Items: items}}}})
			app.mode, app.selectedSubURL = viewSubscription, address
			benchFrames(b, func(c *ui.Context) {
				app.pal = applyMacPlanetTheme(c)
				app.viewSubscriptionItemsList(c)
			})
		})
	}
}

func BenchmarkArticleReader(b *testing.B) {
	const siteID, postID = "site", "article"
	now := time.Now()
	body := strings.Repeat("## Section\n\n- [ ] Task\n\nA synthetic Markdown paragraph.\n\n", 50)
	app := New(&fakeBackend{
		sites:    []store.Site{{ID: siteID, Name: "Benchmark Site", Created: now}},
		articles: []store.Article{{SiteID: siteID, ID: postID, Title: "Post", Content: body, Created: now, Modified: now}},
	})
	app.selectSite(siteID)
	app.selectedReadID = postID
	benchFrames(b, func(c *ui.Context) {
		app.pal = applyMacPlanetTheme(c)
		app.viewArticleReader(c)
	})
}

func benchFrames(b *testing.B, view func(*ui.Context)) {
	tester := ui.NewTester(view, 640, 800)
	tester.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tester.Frame()
	}
}
