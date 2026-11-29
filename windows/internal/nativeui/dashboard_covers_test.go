package nativeui

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func TestWritingDeskCoversEmbedAndDeterministicMapping(t *testing.T) {
	loadWritingDeskCovers()
	if len(writingDeskCovers) != len(writingDeskCoverFiles) {
		t.Fatalf("expected %d decoded covers, got %d", len(writingDeskCoverFiles), len(writingDeskCovers))
	}
	for i, bmp := range writingDeskCovers {
		if bmp == nil {
			t.Fatalf("cover %d (%s) decoded to nil", i, writingDeskCoverFiles[i])
		}
	}

	if got := writingDeskCoverIndex("art:s1:a1", 0); got != -1 {
		t.Fatalf("expected -1 for empty cover slice, got %d", got)
	}

	seen := map[int]bool{}
	for i := range 32 {
		artKey := fmt.Sprintf("art:s1:a%d", i)
		draftKey := fmt.Sprintf("draft:s1:d%d", i)
		idx1 := writingDeskCoverIndex(artKey, len(writingDeskCovers))
		idx2 := writingDeskCoverIndex(artKey, len(writingDeskCovers))
		if idx1 != idx2 {
			t.Fatalf("non-deterministic cover index for %q: %d vs %d", artKey, idx1, idx2)
		}
		if writingDeskCoverFor(artKey) == nil || writingDeskCoverFor(draftKey) == nil {
			t.Fatalf("expected non-nil cover bitmap for %q and %q", artKey, draftKey)
		}
		seen[idx1] = true
		seen[writingDeskCoverIndex(draftKey, len(writingDeskCovers))] = true
	}
	if len(seen) < 4 {
		t.Fatalf("expected covers to distribute across artworks, only saw %d unique indices", len(seen))
	}
}

func cardTopRegionDiffCount(a, b image.Image, r ui.Rect) int {
	if a == nil || b == nil {
		return 0
	}
	x0 := max(int(r.X)+6, a.Bounds().Min.X)
	x1 := min(int(r.X+r.W)-6, a.Bounds().Max.X)
	y0 := max(int(r.Y)+4, a.Bounds().Min.Y)
	y1 := min(int(r.Y+r.H*0.45), a.Bounds().Max.Y)
	diff := 0
	for y := y0; y < y1; y += 2 {
		for x := x0; x < x1; x += 2 {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				diff++
			}
		}
	}
	return diff
}

func TestWritingDeskDarkroomHoverRevealForArticleAndDraft(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{
			{ID: "s1", Name: "山野通信", Created: now.AddDate(0, -1, 0), LastPublished: &now},
		},
		articles: []store.Article{
			{
				ID: "a1", SiteID: "s1", Title: "一封写给秋天的信",
				Content: "傍晚沿河走了半小时，记录风穿过芦苇的声音。",
				Created: now.AddDate(0, 0, -2), Modified: now.AddDate(0, 0, -1),
			},
		},
		drafts: []store.Draft{
			{
				ID: "d1", SiteID: "s1", Title: "第一篇草稿（置顶大纸面）",
				Content: "这篇草稿显示在顶部 Hero Paper Sheet。",
				Created: now.AddDate(0, 0, -1), Modified: now,
			},
			{
				ID: "d2", SiteID: "s1", Title: "第二篇网格草稿",
				Content: "这篇草稿显示在三列文章网格中，也应支持暗房显影。",
				Created: now.AddDate(0, 0, -3), Modified: now.AddDate(0, 0, -2),
			},
		},
	}

	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			app := New(backend)
			tt := ui.NewTester(app.View, 1360, 860)
			tt.SetDark(dark)
			tt.Move(4, 4)
			tt.Frame()
			restImg := tt.Image()

			for _, target := range []string{"一封写给秋天的信", "第二篇网格草稿"} {
				rect, ok := tt.Find(target)
				if !ok {
					t.Fatalf("could not find card %q on Writing Desk", target)
				}
				tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
				tt.Frame()
				tt.Advance(320 * time.Millisecond)
				tt.Frame()
				hoverImg := tt.Image()

				if changed := cardTopRegionDiffCount(restImg, hoverImg, rect); changed < 20 {
					t.Fatalf("expected darkroom cover reveal to visibly update top region of %q (dark=%v), only %d sampled pixels changed", target, dark, changed)
				}

				tt.Move(4, 4)
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
			}
		})
	}
}
