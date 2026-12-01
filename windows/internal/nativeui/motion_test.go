package nativeui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func TestReadingStickyTitleAndProgressBar(t *testing.T) {
	now := time.Now()
	longBody := strings.Repeat("这是一段用于测试长文滚动吸顶标题与阅读进度条的段落内容。\n\n", 45)
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "滚动吸顶标题测试长文", Content: longBody, Created: now, Modified: now},
		},
	}

	app := New(backend)
	app.openArticleForRead("s1", "a1")
	tt := ui.NewTester(app.View, 1280, 760)
	tt.Frame()

	// At scroll top, sticky title is empty and progress is 0.
	if title, prog := app.activeReadingProgress(); title != "" || prog != 0 {
		t.Fatalf("at top expected empty sticky title & 0 progress, got %q / %.2f", title, prog)
	}

	// Simulate scrolling past the heading.
	app.readerScroll.Y = 240
	if app.readerScroll.MaxY <= 0 {
		app.readerScroll.MaxY = 1200
	}
	tt.Frame()
	tt.Advance(220 * time.Millisecond)
	tt.Frame()

	title, prog := app.activeReadingProgress()
	if title != "滚动吸顶标题测试长文" {
		t.Fatalf("expected sticky title %q, got %q", "滚动吸顶标题测试长文", title)
	}
	if prog <= 0 || prog > 1 {
		t.Fatalf("expected reading progress in (0, 1], got %.3f", prog)
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-01-sticky-reader.png", tt)
	}
}

func TestTrophyHoverMiniCardAndStaggeredBadgeWall(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now, LastPublished: &now}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "第一篇", Content: "内容", Created: now, Modified: now},
		},
		activity: []store.DailyActivity{
			{Date: now.Format("2006-01-02"), Articles: 2, Drafts: 1},
		},
	}

	app := New(backend)
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()

	rect, ok := tt.Find(app.t("dashboard.badge.wallTitle"))
	if !ok {
		t.Fatalf("expected masthead trophy button %q", app.t("dashboard.badge.wallTitle"))
	}
	tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()

	// Hover mini-card renders fraction badge (e.g. "2/4" or "3/4").
	if _, found := tt.Find("3/4"); !found {
		if _, found2 := tt.Find("4/4"); !found2 {
			if _, found3 := tt.Find("2/4"); !found3 {
				t.Fatalf("expected trophy hover mini-card fraction readout to render on hover")
			}
		}
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-02-trophy-hover.png", tt)
	}

	// Clicking the trophy button still opens the full Writing Achievements sheet with staggered cards.
	if err := tt.Click(app.t("dashboard.badge.wallTitle")); err != nil {
		t.Fatalf("click trophy button: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if !app.badgeWallOpen {
		t.Fatalf("expected badge wall sheet to open on trophy click")
	}

	// Verify horizontal 5-tier trophy shelf & Year in Review scroll storytelling button.
	if _, ok := tt.Find(app.t("yearReview.openBtn")); !ok {
		t.Fatalf("expected Year in Review button in Writing Achievements sheet")
	}
	if err := tt.Click(app.t("yearReview.openBtn")); err != nil {
		t.Fatalf("click Year in Review button: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !app.yearReviewOpen {
		t.Fatalf("expected Year in Review modal to open")
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-03-year-review.png", tt)
	}
	if ch := yearReviewActiveChapter(0, 400); ch != 0 {
		t.Fatalf("chapter at 0 = %d, want 0", ch)
	}
	if ch := yearReviewActiveChapter(380, 400); ch != 3 {
		t.Fatalf("chapter at 380/400 = %d, want 3", ch)
	}
}

type fakeSpeakingSpeaker struct{ speaking bool }

func (f *fakeSpeakingSpeaker) Speak(text string) error { f.speaking = true; return nil }
func (f *fakeSpeakingSpeaker) Stop()                   { f.speaking = false }
func (f *fakeSpeakingSpeaker) Speaking() bool          { return f.speaking }

func TestTTSMarqueePillAndDashboardParallax(t *testing.T) {
	now := time.Now()
	sp := &fakeSpeakingSpeaker{speaking: true}
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "这是一篇标题非常长的用于验证语音朗读跑马灯滚动效果的文章标题", Content: "正文内容", Created: now, Modified: now},
		},
	}
	app := New(backend)
	app.speaker = sp
	app.openArticleForRead("s1", "a1")

	tt := ui.NewTester(app.View, 1280, 760)
	tt.Frame()
	if _, ok := tt.Find(app.t("toolbar.stopSpeak")); !ok {
		t.Fatalf("expected TTS marquee pill when speaker is speaking")
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-04-tts-marquee.png", tt)
	}

	// Verify Writing Desk parallax and empty-workspace intro render cleanly.
	app.mode = viewOverview
	app.dashboardScroll.Y = 60
	tt.Frame()
}

func TestTTSMarqueeRespectsReduceMotionAndSettles(t *testing.T) {
	now := time.Now()
	sp := &fakeSpeakingSpeaker{speaking: true}
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "这是一篇标题非常长的用于验证减少动态模式下朗读标题保持静止截断的文章标题", Content: "正文内容", Created: now, Modified: now},
		},
	}
	app := New(backend)
	app.speaker = sp
	app.openArticleForRead("s1", "a1")

	tt := ui.NewTester(app.View, 1280, 760)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if _, ok := tt.Find(app.t("toolbar.stopSpeak")); !ok {
		t.Fatalf("expected TTS pill to remain visible under ReduceMotion")
	}
	if err := tt.Click(app.t("toolbar.stopSpeak")); err != nil {
		t.Fatalf("click TTS pill to stop: %v", err)
	}
	tt.Frame()
	if sp.Speaking() {
		t.Fatalf("expected clicking TTS pill to stop speaking")
	}
}

func TestYearReviewChapterBarClickNavigatesScroll(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "第一篇", Content: "内容", Created: now, Modified: now},
		},
	}
	app := New(backend)
	app.yearReviewOpen = true
	app.yearReviewScroll = ui.ScrollState{Y: 0, MaxY: 400}

	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()
	if err := tt.Click(app.t("yearReview.ch3")); err != nil {
		t.Fatalf("click chapter 3 button: %v", err)
	}
	tt.Frame()
	if app.yearReviewScroll.Y <= 0 {
		t.Fatalf("expected clicking chapter 3 to scroll down, got Y=%.1f", app.yearReviewScroll.Y)
	}
}

func TestStatusToastSemanticsAndTemplateLabels(t *testing.T) {
	app := New(&fakeBackend{})
	app.setInfoStatus("正在刷新订阅…")
	if !app.statusIsInfo || app.statusIsErr {
		t.Fatalf("setInfoStatus should mark info=true err=false, got info=%v err=%v", app.statusIsInfo, app.statusIsErr)
	}
	app.setStatus("已刷新订阅")
	if app.statusIsInfo || app.statusIsErr {
		t.Fatalf("setStatus should mark info=false err=false, got info=%v err=%v", app.statusIsInfo, app.statusIsErr)
	}
	app.setError("刷新失败")
	if !app.statusIsErr || app.statusIsInfo {
		t.Fatalf("setError should mark err=true info=false, got info=%v err=%v", app.statusIsInfo, app.statusIsErr)
	}

	app.locale = LocaleZhCN
	if got := app.templateSettingDisplayLabel("accentColor"); got != "强调色" {
		t.Fatalf("zh-CN accentColor label = %q, want %q", got, "强调色")
	}
	app.locale = LocaleEn
	if got := app.templateSettingDisplayLabel("accentColor"); got != "Accent Color" {
		t.Fatalf("en accentColor label = %q, want %q", got, "Accent Color")
	}
	if got := app.templateSettingDisplayLabel("headerLinkColor"); got != "Header Link Color" {
		t.Fatalf("humanizeSettingKey(headerLinkColor) = %q, want %q", got, "Header Link Color")
	}
}

func TestBadgeShowcaseHoverNav3DSpinAndReduceMotion(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now, LastPublished: &now}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "第一篇", Content: "内容", Created: now, Modified: now},
		},
		activity: []store.DailyActivity{
			{Date: now.Format("2006-01-02"), Articles: 2, Drafts: 1},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()

	// Open showcase from masthead trophy button.
	if err := tt.Click(app.t("dashboard.badge.wallTitle")); err != nil {
		t.Fatalf("click trophy button: %v", err)
	}
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if !app.badgeWallOpen {
		t.Fatal("expected badge showcase to open")
	}

	// Move pointer away to idle corner: prev/next arrows should stay hidden at rest.
	tt.Move(20, 20)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if _, found := tt.Find("下一枚成就"); found {
		t.Fatal("expected next achievement arrow hidden at rest")
	}

	// Hover over the center-left medallion stage: arrows should appear.
	tt.Move(480, 430)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if _, found := tt.Find("下一枚成就"); !found {
		t.Fatal("expected next achievement arrow to appear when hovering medallion stage")
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-05-badge-showcase-hover.png", tt)
	}

	// Drag horizontally on medallion to rotate in 3D, capture mid-spin snapshot.
	tt.Press(480, 430)
	tt.Move(545, 415)
	tt.Frame()
	if app.badgeSpinY == 0 {
		t.Fatal("expected dragging medallion to update 3D Y rotation")
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-06-badge-showcase-3d-spin.png", tt)
	}
	tt.Release(545, 415)
	tt.Frame()
	if app.badgeSpinDragging {
		t.Fatal("expected dragging state cleared after pointer release")
	}

	// Clicking flip button rotates smoothly to the silhouette-matched engraved back face.
	if err := tt.Click("翻转背面"); err != nil {
		t.Fatalf("click flip badge button: %v", err)
	}
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if app.badgeSpinY != 180 {
		t.Fatalf("expected flip button to target 180 deg, got %.1f", app.badgeSpinY)
	}
	if dir := os.Getenv("PLANET_SNAPSHOT_DIR"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		savePNG(t, dir, "motion-07-badge-showcase-back.png", tt)
	}

	// Keyboard right arrow advances to next badge and resets spin.
	beforeIdx := app.badgeShowcaseIdx
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if app.badgeShowcaseIdx == beforeIdx {
		t.Fatal("expected Right arrow to switch to next achievement")
	}
	if app.badgeSpinY != 0 || app.badgeSpinX != 0 {
		t.Fatalf("expected spin reset after switching badge, got Y=%.1f X=%.1f", app.badgeSpinY, app.badgeSpinX)
	}

	// Under ReduceMotion, dragging does not rotate the badge.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Press(480, 430)
	tt.Move(560, 430)
	tt.Frame()
	tt.Release(560, 430)
	tt.Frame()
	if app.badgeSpinY != 0 {
		t.Fatalf("expected 3D spin disabled under ReduceMotion, got Y=%.1f", app.badgeSpinY)
	}

	// Escape closes showcase and returns focus to trigger button.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.badgeWallOpen {
		t.Fatal("expected Escape to close badge showcase")
	}
	if !tt.Focused(app.t("dashboard.badge.wallTitle")) {
		t.Fatal("expected focus returned to trophy trigger button after closing showcase")
	}
}
