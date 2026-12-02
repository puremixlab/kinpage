package nativeui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func TestExtractMarkdownOutlineIgnoresCodeFencesAndCleansInlineMarkup(t *testing.T) {
	md := strings.Join([]string{
		"Intro paragraph before any heading.",
		"",
		"## 1. **访问解析链路**",
		"Body text.",
		"```bash",
		"# Not a heading inside fenced code",
		"## Also ignored",
		"```",
		"### [ENS 链上记录](https://ens.domains)",
		"More text.",
		"### `公共网关接入` ##",
		"Final text.",
	}, "\n")

	headings, sections := extractMarkdownOutline(md)
	if len(headings) != 3 {
		t.Fatalf("got %d headings, want 3: %+v", len(headings), headings)
	}
	wantTitles := []string{"1. 访问解析链路", "ENS 链上记录", "公共网关接入"}
	wantLevels := []int{2, 3, 3}
	for i, h := range headings {
		if h.Title != wantTitles[i] || h.Level != wantLevels[i] {
			t.Errorf("heading[%d] = (level=%d, title=%q), want (level=%d, title=%q)", i, h.Level, h.Title, wantLevels[i], wantTitles[i])
		}
	}
	if len(sections) != 4 || sections[0].HeadingIndex != -1 || sections[1].HeadingIndex != 0 || sections[3].HeadingIndex != 2 {
		t.Fatalf("unexpected sections: %+v", sections)
	}
}

func TestEstimateReadingMinutes(t *testing.T) {
	if got := estimateReadingMinutes("短文"); got != 1 {
		t.Fatalf("short article minutes = %d, want 1", got)
	}
	longZH := strings.Repeat("这是一段用于测试中文阅读时长估算的正文内容。", 60)
	if got := estimateReadingMinutes(longZH); got < 3 {
		t.Fatalf("long zh article minutes = %d, want >= 3", got)
	}
}

func TestReaderOutlineToggleScrollspyProgressAndJump(t *testing.T) {
	now := time.Now()
	body := strings.Join([]string{
		"导语段落。",
		"",
		"## 1. 访问解析链路",
		strings.Repeat("正文内容用于撑开阅读高度。\n\n", 15),
		"### ENS 链上记录",
		strings.Repeat("更多正文内容用于测试滚动定位。\n\n", 15),
		"### 公共网关接入",
		strings.Repeat("结尾段落内容。\n\n", 15),
	}, "\n")
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "kinpage", Created: now}},
		articles: []store.Article{{
			ID:       "a1",
			SiteID:   "s1",
			Title:    "邻页站点发布与访问机制",
			Slug:     "publishing-and-access-mechanism",
			Content:  body,
			Created:  now,
			Modified: now,
		}},
	}

	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click("kinpage"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if app.readerOutlineOpen {
		t.Fatal("outline should start closed")
	}

	// Clicking the "摘要" button opens the outline panel.
	if err := tt.Click(app.t("reader.side.outline")); err != nil {
		t.Fatalf("click outline toggle: %v", err)
	}
	if !app.readerOutlineOpen {
		t.Fatal("expected outline panel to open")
	}
	tt.Frame()

	// Verify scrollspy tracks active heading and progress percentage updates.
	headings, _ := extractMarkdownOutline(body)
	app.readerScroll.MaxY = 1000
	app.readerHeadingOffsets = []float32{120, 460, 820}

	app.readerScroll.Y = 0
	if got := app.activeOutlineHeadingIndex(headings); got != 0 {
		t.Fatalf("at Y=0 active heading = %d, want 0", got)
	}
	app.readerScroll.Y = 480
	if got := app.activeOutlineHeadingIndex(headings); got != 1 {
		t.Fatalf("at Y=480 active heading = %d, want 1", got)
	}
	if pct := app.readerProgressFraction(body); pct < 0.47 || pct > 0.49 {
		t.Fatalf("at Y=480/1000 progress = %f, want ~0.48", pct)
	}
	app.readerScroll.Y = 1000
	if got := app.activeOutlineHeadingIndex(headings); got != 2 {
		t.Fatalf("at bottom active heading = %d, want 2", got)
	}

	// Clicking a heading item jumps readerScroll (with ReduceMotion immediate jump).
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	app.readerScroll.Y = 0
	tt.Frame()
	if err := tt.Click(app.tf("reader.outline.jumpTo", "ENS 链上记录")); err != nil {
		t.Fatalf("click outline item: %v", err)
	}
	if app.readerScroll.Y <= 0 {
		t.Fatalf("expected scroll jump > 0, got Y=%f (offsets=%v)", app.readerScroll.Y, app.readerHeadingOffsets)
	}

	// Optionally save visual snapshots when PLANET_SNAPSHOT_DIR is set.
	if dir := strings.TrimSpace(os.Getenv("PLANET_SNAPSHOT_DIR")); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		tt.Frame()
		savePNG(t, dir, "reader-outline-light.png", tt)
		tt.SetDark(true)
		tt.Frame()
		savePNG(t, dir, "reader-outline-dark.png", tt)
		tt.SetDark(false)
	}

	// Clicking "摘要" again closes the outline panel.
	if err := tt.Click(app.t("reader.side.outline")); err != nil {
		t.Fatalf("click outline toggle to close: %v", err)
	}
	if app.readerOutlineOpen {
		t.Fatal("expected outline panel to close")
	}
}
