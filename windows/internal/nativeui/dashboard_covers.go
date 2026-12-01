package nativeui

import (
	"embed"
	"hash/fnv"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/covers/*.jpg
var writingDeskCoversFS embed.FS

var writingDeskCoverFiles = []string{
	"assets/covers/blind-wave.jpg",
	"assets/covers/deckled-layers.jpg",
	"assets/covers/folded-vellum.jpg",
	"assets/covers/graphite-arc.jpg",
	"assets/covers/ink-bloom.jpg",
	"assets/covers/linen-ribbon.jpg",
	"assets/covers/sage-book-edge.jpg",
	"assets/covers/window-shadow.jpg",
}

var (
	writingDeskCoversOnce sync.Once
	writingDeskCovers     []*ui.Bitmap
)

var darkroomRevealTransition = ui.ElementTransition{
	Duration:     280 * time.Millisecond,
	ExitDuration: 220 * time.Millisecond,
	Enter:        &ui.Motion{Opacity: 0, Y: -8},
	Exit:         &ui.Motion{Opacity: 0, Y: -4},
}

func loadWritingDeskCovers() {
	writingDeskCoversOnce.Do(func() {
		writingDeskCovers = make([]*ui.Bitmap, 0, len(writingDeskCoverFiles))
		for _, path := range writingDeskCoverFiles {
			raw, err := writingDeskCoversFS.ReadFile(path)
			if err != nil {
				continue
			}
			bmp, err := ui.DecodeBitmapScaled(raw, 480)
			if err != nil || bmp == nil {
				continue
			}
			writingDeskCovers = append(writingDeskCovers, bmp)
		}
	})
}

// writingDeskCoverIndex deterministically maps a card cache key (article or
// draft) to one of the embedded cover artworks so each card keeps a stable
// tactile paper/bookbinding texture across reloads.
func writingDeskCoverIndex(key string, count int) int {
	if count <= 0 {
		return -1
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return int(h.Sum32() % uint32(count))
}

func writingDeskCoverFor(key string) *ui.Bitmap {
	loadWritingDeskCovers()
	idx := writingDeskCoverIndex(key, len(writingDeskCovers))
	if idx < 0 || idx >= len(writingDeskCovers) {
		return nil
	}
	return writingDeskCovers[idx]
}

// viewDarkroomCoverOverlay renders the hover/focus-revealed "Darkroom Reveal"
// cover layer behind Writing Desk article and draft cards. At rest the card
// stays pure Sequoia Letterpress paper; on hover or keyboard focus the card's
// artwork gently develops under a vertical paper-fade scrim tuned for Light and
// Dark legibility.
func viewDarkroomCoverOverlay(c *ui.Context, key string, bmp *ui.Bitmap, revealed bool, pal macPalette) {
	if bmp == nil || !revealed {
		return
	}
	base := pal.prefsCard
	topAlpha := float32(0.32)
	midAlpha := float32(0.86)
	botAlpha := float32(0.96)
	imgOpacity := float32(0.92)
	if pal.dark {
		topAlpha = 0.52
		midAlpha = 0.88
		botAlpha = 0.97
		imgOpacity = 0.78
	}
	ui.Box(c.Key(key)).Absolute().Fill().ZIndex(0).Transition(darkroomRevealTransition).Children(func() {
		ui.Image(c, bmp).Absolute().Fill().Fit(ui.Cover).Opacity(imgOpacity)
		ui.Box(c).Absolute().Fill().LinearGradient(ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: base.Alpha(topAlpha), At: 0},
				{Color: base.Alpha(midAlpha), At: 0.56},
				{Color: base.Alpha(botAlpha), At: 1},
			},
		})
	})
}
