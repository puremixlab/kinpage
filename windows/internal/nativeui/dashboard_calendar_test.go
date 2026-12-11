package nativeui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func TestChineseLunarDateAndSolarTerm(t *testing.T) {
	cases := []struct {
		date      time.Time
		wantLunar string
		wantTerm  string
	}{
		{time.Date(2025, 1, 29, 12, 0, 0, 0, time.UTC), "农历正月初一", ""},
		{time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC), "农历正月初一", ""},
		{time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC), "农历四月初五", "小满"},
		{time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC), "农历十月廿九", "大雪"},
		{time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC), "农历十月三十", ""},
	}
	for _, tc := range cases {
		if got := formatChineseLunarDate(tc.date); got != tc.wantLunar {
			t.Errorf("formatChineseLunarDate(%s) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.wantLunar)
		}
		if got := chineseSolarTerm(tc.date); got != tc.wantTerm {
			t.Errorf("chineseSolarTerm(%s) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.wantTerm)
		}
	}
}

func writeSyntheticCalendarPNG(t *testing.T, dst string, accent color.NRGBA) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 64, 80))
	for y := range 80 {
		for x := range 64 {
			if x >= 12 && x < 52 && y >= 14 && y < 66 {
				img.SetNRGBA(x, y, accent)
			} else {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode synthetic calendar png: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(dst), err)
	}
	if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

func TestCalendarAssets365AndExternalMultiStyleDecode(t *testing.T) {
	loadCalendarData()
	if len(calendarEntries) != 365 {
		t.Fatalf("expected 365 calendar entries, got %d", len(calendarEntries))
	}

	// Leap day gracefully falls back to 02-28.
	leap := calendarEntryFor(time.Date(2024, 2, 29, 12, 0, 0, 0, time.Local))
	if leap.Quote == "" || leap.Almanac == "" {
		t.Fatalf("expected leap day fallback quote and almanac, got %+v", leap)
	}

	// Set up an isolated 6-style external directory so the test is deterministic in CI.
	tmpRoot := t.TempDir()
	styles := []string{
		"00-classic-watercolor",
		"01-picture-book-wash",
		"02-ink-line-white",
		"03-atmospheric-wash",
		"04-dramatic-pigment",
		"05-porcelain-pattern",
	}
	for i, s := range styles {
		writeSyntheticCalendarPNG(t, filepath.Join(tmpRoot, s, "12-08.png"), color.NRGBA{
			R: uint8(40 + i*30), G: uint8(90 + i*20), B: uint8(160 - i*15), A: 255,
		})
	}
	t.Setenv("KINPAGE_CALENDAR_DIR", tmpRoot)
	resetCalendarArtIndexForTest()
	t.Cleanup(resetCalendarArtIndexForTest)

	if got := calendarStyleCount(); got != 6 {
		t.Fatalf("expected 6 external calendar art styles, got %d (%v)", got, calendarStyleNames())
	}

	sampleDate := time.Date(2026, 12, 8, 12, 0, 0, 0, time.Local)
	for s := range 6 {
		if bmp := calendarArtworkForStyle(sampleDate, s); bmp == nil {
			t.Fatalf("expected decoded watercolor bitmap for style %d (%s)", s, calendarStyleNames()[s])
		}
	}
}

func TestDashboardCalendar16LayoutsShuffleAndPersistence(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{
			{ID: "s1", Name: "山野通信", Created: now, LastPublished: &now},
		},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "第一篇", Content: "正文", Created: now, Modified: now},
		},
		activity: []store.DailyActivity{
			{Date: now.Format("2006-01-02"), Articles: 1},
		},
	}

	prefsFile := filepath.Join(t.TempDir(), "nativeui-layout.json")
	app := New(backend)
	app.EnablePrefsPersistence(prefsFile)
	tt := ui.NewTester(app.View, 1360, 900)
	tt.Frame()

	initialID := app.activeCalendarLayoutID(now)
	seen := map[int]bool{initialID: true}

	// Cycle through all 16 hidden combinations via the single shuffle button.
	for i := 0; i < calendarLayoutCount; i++ {
		if err := tt.Click("换一版"); err != nil {
			t.Fatalf("step %d: expected shuffle button to be clickable: %v", i, err)
		}
		tt.Frame()
		cur := app.activeCalendarLayoutID(now)
		seen[cur] = true
		if _, ok := tt.Find("累计写作天数"); !ok {
			t.Fatalf("layout %d: expected original active_days badge to remain visible", cur)
		}
	}
	if len(seen) != calendarLayoutCount {
		t.Fatalf("expected all %d combinations visited, saw %d", calendarLayoutCount, len(seen))
	}

	// Advance 1 step and verify both layout and style persist across restart.
	if err := tt.Click("换一版"); err != nil {
		t.Fatalf("failed to click shuffle: %v", err)
	}
	wantID := app.activeCalendarLayoutID(now)
	wantStyle := app.activeCalendarStyleID(now)
	if err := app.maybeSaveLayoutPrefs(); err != nil {
		t.Fatalf("save prefs failed: %v", err)
	}

	reloaded := New(backend)
	reloaded.EnablePrefsPersistence(prefsFile)
	if got := reloaded.activeCalendarLayoutID(now); got != wantID {
		t.Fatalf("reloaded calendar layout = %d, want %d", got, wantID)
	}
	if got := reloaded.activeCalendarStyleID(now); got != wantStyle {
		t.Fatalf("reloaded calendar style = %d, want %d", got, wantStyle)
	}
}

func TestDashboardCalendarStyleSnapshots(t *testing.T) {
	outDir := os.Getenv("PLANET_CAL_SNAPSHOT_DIR")
	if outDir == "" {
		t.Skip("set PLANET_CAL_SNAPSHOT_DIR to dump calendar layout snapshots")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{
			{ID: "s1", Name: "山野通信", AvatarPNG: mustPresetAvatar(t, "fern"), Created: now.AddDate(0, -1, 0), LastPublished: &now},
			{ID: "s2", Name: "设计观察", AvatarPNG: mustPresetAvatar(t, "fox"), Created: now.AddDate(0, -2, 0)},
			{ID: "s3", Name: "生活里的小记录", AvatarPNG: mustPresetAvatar(t, "tea"), Created: now.AddDate(0, -3, 0)},
		},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "一封写给秋天的信", Content: "正文", Created: now.AddDate(0, 0, -2), Modified: now.AddDate(0, 0, -1)},
			{ID: "a2", SiteID: "s2", Title: "少一点装饰，多一点内容", Content: "正文", Created: now.AddDate(0, 0, -4), Modified: now.AddDate(0, 0, -3)},
		},
		drafts: []store.Draft{
			{ID: "d1", SiteID: "s1", Title: "把散落的想法，慢慢写成一篇文章", Content: "正文", Created: now, Modified: now},
		},
		activity: []store.DailyActivity{
			{Date: now.AddDate(0, 0, -6).Format("2006-01-02"), Articles: 1},
			{Date: now.AddDate(0, 0, -2).Format("2006-01-02"), Articles: 2},
			{Date: now.Format("2006-01-02"), Articles: 1, Drafts: 1},
		},
	}

	app := New(backend)
	tt := ui.NewTester(app.View, 1360, 860)
	today := now.Format("2006-01-02")

	samples := []struct {
		id   int
		dark bool
		name string
	}{
		{0, false, "cal-00-opendesk-left-art.png"},
		{1, false, "cal-01-opendesk-right-art.png"},
		{2, false, "cal-02-opendesk-center-art.png"},
		{3, false, "cal-03-opendesk-prose-top.png"},
		{5, false, "cal-05-scatter-right-art.png"},
		{8, false, "cal-08-backdrop-light.png"},
		{9, true, "cal-09-backdrop-dark.png"},
		{12, false, "cal-12-essay-light.png"},
	}

	for _, s := range samples {
		app.calendarLayoutDate = today
		app.calendarLayoutID = s.id
		tt.SetDark(s.dark)
		tt.Frame()
		tt.Frame()
		savePNG(t, outDir, fmt.Sprintf("%s", s.name), tt)
	}
}
