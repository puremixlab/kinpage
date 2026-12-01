package nativeui

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"sync"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

// Embed only the 256x256 scaled copies so the desktop binary stays lean while
// keeping the original high-resolution master PNGs untouched in assets/achievements/.
//
//go:embed assets/achievements/scaled/medals/*.png assets/achievements/scaled/trophies/*.png
var achievementArtworkFS embed.FS

var (
	achievementArtOnce    sync.Once
	medalBitmaps          map[store.WritingBadgeKind]*ui.Bitmap
	medalRimBitmaps       map[store.WritingBadgeKind]*ui.Bitmap
	medalBackLightBitmaps map[store.WritingBadgeKind]*ui.Bitmap
	medalBackDarkBitmaps  map[store.WritingBadgeKind]*ui.Bitmap
	trophyBitmaps         map[string]*ui.Bitmap
)

func loadAchievementArtwork() {
	achievementArtOnce.Do(func() {
		medalBitmaps = make(map[store.WritingBadgeKind]*ui.Bitmap, 4)
		medalRimBitmaps = make(map[store.WritingBadgeKind]*ui.Bitmap, 4)
		medalBackLightBitmaps = make(map[store.WritingBadgeKind]*ui.Bitmap, 4)
		medalBackDarkBitmaps = make(map[store.WritingBadgeKind]*ui.Bitmap, 4)
		medalFiles := map[store.WritingBadgeKind]string{
			store.BadgeKindActiveDays: "assets/achievements/scaled/medals/active-days.png",
			store.BadgeKindStreak:     "assets/achievements/scaled/medals/streak.png",
			store.BadgeKindPublished:  "assets/achievements/scaled/medals/published.png",
			store.BadgeKindPlanet:     "assets/achievements/scaled/medals/planet.png",
		}
		for kind, path := range medalFiles {
			if raw, err := achievementArtworkFS.ReadFile(path); err == nil {
				if bmp, err := ui.DecodeBitmapScaled(raw, 256); err == nil {
					medalBitmaps[kind] = bmp
				}
				if rim, backL, backD := buildMedalExtrusionBitmaps(raw); rim != nil {
					medalRimBitmaps[kind] = rim
					medalBackLightBitmaps[kind] = backL
					medalBackDarkBitmaps[kind] = backD
				}
			}
		}

		trophyBitmaps = make(map[string]*ui.Bitmap, 5)
		for _, tier := range []string{"bronze", "silver", "gold", "platinum", "orbit"} {
			path := "assets/achievements/scaled/trophies/" + tier + ".png"
			if raw, err := achievementArtworkFS.ReadFile(path); err == nil {
				if bmp, err := ui.DecodeBitmapScaled(raw, 256); err == nil {
					trophyBitmaps[tier] = bmp
				}
			}
		}
	})
}

// buildMedalExtrusionBitmaps derives silhouette-matched metallic rim and brushed
// back-face bitmaps from the medal's alpha channel once at startup.
func buildMedalExtrusionBitmaps(raw []byte) (rimBmp, backLightBmp, backDarkBmp *ui.Bitmap) {
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, nil
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, nil, nil
	}

	alpha := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			_, _, _, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			alpha[y*w+x] = uint8(a >> 8)
		}
	}

	isEdge := func(x, y int) bool {
		if alpha[y*w+x] < 24 {
			return false
		}
		for dy := -4; dy <= 4; dy += 2 {
			for dx := -4; dx <= 4; dx += 2 {
				nx, ny := x+dx, y+dy
				if nx < 0 || nx >= w || ny < 0 || ny >= h || alpha[ny*w+nx] < 24 {
					return true
				}
			}
		}
		return false
	}

	rimImg := image.NewNRGBA(image.Rect(0, 0, w, h))
	backLight := image.NewNRGBA(image.Rect(0, 0, w, h))
	backDark := image.NewNRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		fy := float32(y) / float32(h)
		for x := 0; x < w; x++ {
			a := alpha[y*w+x]
			if a == 0 {
				continue
			}
			fx := float32(x) / float32(w)
			// Metallic champagne-bronze gradient for the 3D thickness rim.
			sheen := 1.0 - 0.24*fy + 0.08*(1.0-fx)
			rimImg.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(192 * sheen),
				G: clampByte(174 * sheen),
				B: clampByte(146 * sheen),
				A: a,
			})

			// Subtle brushed diagonal metallic grain for back faces.
			grain := float32(((x+y)%6)-3) * 1.4
			edge := isEdge(x, y)
			if edge {
				backLight.SetNRGBA(x, y, color.NRGBA{R: 204, G: 189, B: 164, A: a})
				backDark.SetNRGBA(x, y, color.NRGBA{R: 112, G: 104, B: 92, A: a})
			} else {
				lShade := 1.0 - 0.07*fy + 0.04*(1.0-fx)
				backLight.SetNRGBA(x, y, color.NRGBA{
					R: clampByte(242*lShade + grain),
					G: clampByte(238*lShade + grain),
					B: clampByte(230*lShade + grain),
					A: a,
				})
				dShade := 1.0 - 0.10*fy + 0.05*(1.0-fx)
				backDark.SetNRGBA(x, y, color.NRGBA{
					R: clampByte(48*dShade + grain*0.6),
					G: clampByte(50*dShade + grain*0.6),
					B: clampByte(56*dShade + grain*0.6),
					A: a,
				})
			}
		}
	}

	encode := func(img image.Image) *ui.Bitmap {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil
		}
		bmp, err := ui.DecodeBitmapScaled(buf.Bytes(), 256)
		if err != nil {
			return nil
		}
		return bmp
	}
	return encode(rimImg), encode(backLight), encode(backDark)
}

func clampByte(v float32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func medalBitmapFor(kind store.WritingBadgeKind) *ui.Bitmap {
	loadAchievementArtwork()
	return medalBitmaps[kind]
}

func medalRimBitmapFor(kind store.WritingBadgeKind) *ui.Bitmap {
	loadAchievementArtwork()
	return medalRimBitmaps[kind]
}

func medalBackBitmapFor(kind store.WritingBadgeKind, dark bool) *ui.Bitmap {
	loadAchievementArtwork()
	if dark {
		return medalBackDarkBitmaps[kind]
	}
	return medalBackLightBitmaps[kind]
}

func trophyBitmapFor(tier string) *ui.Bitmap {
	loadAchievementArtwork()
	return trophyBitmaps[tier]
}

func writingTrophyRank(badges []store.WritingBadge) (tierKey string, titleKey string, unlocked bool) {
	totalTier := 0
	for _, b := range badges {
		if b.Unlocked {
			unlocked = true
			totalTier += b.Tier
		}
	}
	switch {
	case totalTier >= 15:
		return "orbit", "dashboard.badge.trophy.orbit", unlocked
	case totalTier >= 11:
		return "platinum", "dashboard.badge.trophy.platinum", unlocked
	case totalTier >= 7:
		return "gold", "dashboard.badge.trophy.gold", unlocked
	case totalTier >= 4:
		return "silver", "dashboard.badge.trophy.silver", unlocked
	default:
		return "bronze", "dashboard.badge.trophy.bronze", unlocked
	}
}
