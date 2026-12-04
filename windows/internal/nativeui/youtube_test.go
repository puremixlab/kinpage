package nativeui

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/feeds"
	"windows/internal/store"
)

func TestNativeUIYouTubeVideoCardRendersAndOpensBrowser(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
		articles: []store.Article{
			{
				ID:      "a1",
				SiteID:  "s1",
				Title:   "嵌入视频测试",
				Content: "正文开始：\nhttps://www.youtube.com/watch?v=dQw4w9WgXcQ\n\n<iframe width=\"560\" height=\"315\" src=\"https://www.youtube.com/embed/M7lc1UVf-VE\" title=\"YouTube API Demo\" allowfullscreen></iframe>",
				Created: now, Modified: now,
			},
		},
	}
	app := New(backend)
	var openedURL string
	app.openExternal = func(u string) error {
		openedURL = u
		return nil
	}

	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	app.selectSite("s1")
	tt.Frame()

	if !tt.HasText("#YouTube") || !tt.HasText("youtu.be/dQw4w9WgXcQ") || !tt.HasText("YouTube API Demo") {
		t.Fatal("expected native YouTube video cards with #YouTube badge to render in article reader")
	}

	if err := tt.Click("YouTube 视频 · youtu.be/dQw4w9WgXcQ"); err != nil {
		t.Fatalf("click YouTube card: %v", err)
	}
	if openedURL != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Fatalf("expected click to open YouTube watch URL, got %q", openedURL)
	}

	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		tt.SetDark(false)
		tt.Frame()
		savePNG(t, dir, "youtube-reader-light.png", tt)
		tt.SetDark(true)
		tt.Frame()
		tt.Advance(220 * time.Millisecond)
		tt.Frame()
		savePNG(t, dir, "youtube-reader-dark.png", tt)
	}
}

func TestNativeUISubscriptionYouTubeEmbedsParseAndRender(t *testing.T) {
	now := time.Now()
	htmlBody := `<p>Intro paragraph</p>` +
		`<iframe width="560" height="315" src="https://www.youtube.com/embed/M7lc1UVf-VE" title="YouTube API Demo" allowfullscreen></iframe>` +
		`<iframe data-src="//www.youtube-nocookie.com/embed/dQw4w9WgXcQ"></iframe>` +
		`<figure class="media"><oembed url="https://youtu.be/jNQXAC9IVRw"></oembed></figure>` +
		`<p><a href="https://www.youtube.com/watch?v=aqz-KE-bpKQ"><img src="https://example.com/thumb.jpg" alt="Big Buck Bunny"></a></p>`

	backend := &fakeBackend{
		subscriptions: []store.Subscription{
			{
				URL: "https://example.com/feed",
				Feed: feeds.Feed{
					Title: "Video Blog",
					Items: []feeds.Item{
						{
							ID:        "post-yt-1",
							Title:     "Subscribed Post with YouTube",
							Link:      "https://example.com/posts/yt",
							Content:   htmlBody,
							Published: now.Format(time.RFC3339),
						},
					},
				},
			},
		},
	}
	app := New(backend)
	var openedURL string
	app.openExternal = func(u string) error {
		openedURL = u
		return nil
	}

	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click("Video Blog"); err != nil {
		t.Fatalf("select subscription: %v", err)
	}
	tt.Frame()

	for _, want := range []string{
		"#YouTube",
		"YouTube API Demo",
		"youtu.be/M7lc1UVf-VE",
		"youtu.be/dQw4w9WgXcQ",
		"youtu.be/jNQXAC9IVRw",
		"Big Buck Bunny",
		"youtu.be/aqz-KE-bpKQ",
	} {
		if !tt.HasText(want) {
			t.Fatalf("expected subscribed article reader to contain %q", want)
		}
	}

	if err := tt.Click("YouTube API Demo · youtu.be/M7lc1UVf-VE"); err != nil {
		t.Fatalf("click embedded YouTube card: %v", err)
	}
	if openedURL != "https://www.youtube.com/watch?v=M7lc1UVf-VE" {
		t.Fatalf("expected click to open YouTube watch URL, got %q", openedURL)
	}
}
