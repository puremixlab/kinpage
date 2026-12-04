package nativeui

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
