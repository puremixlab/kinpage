package nativeui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/store"
)

const (
	badgeTrayHeight = float32(76)
	badgeTileSize   = float32(46)
)

type badgeVisualSpec struct {
	defaultTilt float32
	defaultPos  ui.Point
	textTopPad  float32
	shortTag    string
	lightSVG    *ui.SVG
	darkSVG     *ui.SVG
	lockedLight *ui.SVG
	lockedDark  *ui.SVG
	lightInk    ui.Color
	darkInk     ui.Color
	lightAccent ui.Color
	darkAccent  ui.Color
}

var (
	// 1. Scalloped flower seal (Total Active Days) — muted slate-lavender enamel.
	svgBadgeFlowerLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gfl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#f3f1fa"/><stop offset="100%" stop-color="#e2dff2"/></linearGradient></defs><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 3.8)" fill="#0f172a" opacity="0.09"/><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="url(#gfl)" stroke="#ffffff" stroke-width="2" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.5" fill="none" stroke="#c3bce2" stroke-width="0.9" stroke-dasharray="2 2"/></svg>`))
	svgBadgeFlowerDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gfd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#312f44"/><stop offset="100%" stop-color="#242333"/></linearGradient></defs><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 4)" fill="#000000" opacity="0.34"/><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="url(#gfd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.5" fill="none" stroke="#5c5686" stroke-width="0.9" stroke-dasharray="2 2"/></svg>`))

	// 2. Soft wavy crest (Writing Streak) — muted sage-celadon enamel.
	svgBadgeStreakLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gsl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#edf6f1"/><stop offset="100%" stop-color="#d9ebe1"/></linearGradient></defs><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" transform="translate(0 1.8)" fill="#0f172a" opacity="0.09"/><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="url(#gsl)" stroke="#ffffff" stroke-width="2" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.2" fill="none" stroke="#a9ccb9" stroke-width="0.9"/></svg>`))
	svgBadgeStreakDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gsd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#25362e"/><stop offset="100%" stop-color="#1d2a24"/></linearGradient></defs><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" transform="translate(0 2)" fill="#000000" opacity="0.34"/><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="url(#gsd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.2" fill="none" stroke="#456e59" stroke-width="0.9"/></svg>`))

	// 3. Rounded triangle stamp (Published Articles) — muted dusty-rose enamel.
	svgBadgeTriLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gtl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#faf0f2"/><stop offset="100%" stop-color="#eedde1"/></linearGradient></defs><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" transform="translate(0 1.8)" fill="#0f172a" opacity="0.09"/><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="url(#gtl)" stroke="#ffffff" stroke-width="2" stroke-linejoin="round"/><path d="M25.6 13.6C26.7 11.7 29.3 11.7 30.4 13.6L43.9 37.3C45 39.2 43.6 41.5 41.5 41.5H14.5C12.4 41.5 11 39.2 12.1 37.3Z" fill="none" stroke="#d8b5bf" stroke-width="0.9"/></svg>`))
	svgBadgeTriDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gtd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#3a2a30"/><stop offset="100%" stop-color="#2c2025"/></linearGradient></defs><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" transform="translate(0 2)" fill="#000000" opacity="0.34"/><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="url(#gtd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5" stroke-linejoin="round"/><path d="M25.6 13.6C26.7 11.7 29.3 11.7 30.4 13.6L43.9 37.3C45 39.2 43.6 41.5 41.5 41.5H14.5C12.4 41.5 11 39.2 12.1 37.3Z" fill="none" stroke="#6f4c58" stroke-width="0.9"/></svg>`))

	// 4. Brushed pewter medallion coin (Published Planet Sites).
	svgBadgeCoinLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gcl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#f6f7f9"/><stop offset="52%" stop-color="#e8ebf0"/><stop offset="100%" stop-color="#dfe3eb"/></linearGradient></defs><circle cx="28" cy="29.8" r="21.5" fill="#0f172a" opacity="0.09"/><circle cx="28" cy="28" r="21.5" fill="url(#gcl)" stroke="#ffffff" stroke-width="2"/><circle cx="28" cy="28" r="17.2" fill="none" stroke="#c7cdd9" stroke-width="0.9"/><circle cx="28" cy="28" r="14.2" fill="none" stroke="#d8dde6" stroke-width="0.7" stroke-dasharray="1.5 2"/></svg>`))
	svgBadgeCoinDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gcd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#363942"/><stop offset="100%" stop-color="#262830"/></linearGradient></defs><circle cx="28" cy="30" r="21.5" fill="#000000" opacity="0.34"/><circle cx="28" cy="28" r="21.5" fill="url(#gcd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5"/><circle cx="28" cy="28" r="17.2" fill="none" stroke="#585e6e" stroke-width="0.9"/><circle cx="28" cy="28" r="14.2" fill="none" stroke="#454a57" stroke-width="0.7" stroke-dasharray="1.5 2"/></svg>`))

	// Shape-matched frosted silhouettes for locked badges in the Achievement Wall.
	svgBadgeFlowerLockedLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeFlowerLockedDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))

	svgBadgeStreakLockedLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeStreakLockedDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))

	svgBadgeTriLockedLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeTriLockedDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))

	svgBadgeCoinLockedLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><circle cx="28" cy="28" r="21" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5"/><circle cx="28" cy="28" r="15.5" fill="none" stroke="#e2e5ec" stroke-width="0.8"/></svg>`))
	svgBadgeCoinLockedDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><circle cx="28" cy="28" r="21" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5"/><circle cx="28" cy="28" r="15.5" fill="none" stroke="rgba(255,255,255,0.06)" stroke-width="0.8"/></svg>`))
)

func badgeVisualFor(kind store.WritingBadgeKind) badgeVisualSpec {
	switch kind {
	case store.BadgeKindActiveDays:
		return badgeVisualSpec{
			defaultTilt: -6,
			defaultPos:  ui.Point{X: 8, Y: 10},
			shortTag:    "DAYS",
			lightSVG:    svgBadgeFlowerLight,
			darkSVG:     svgBadgeFlowerDark,
			lockedLight: svgBadgeFlowerLockedLight,
			lockedDark:  svgBadgeFlowerLockedDark,
			lightInk:    ui.Hex("#4c4375"),
			darkInk:     ui.Hex("#cac4ed"),
			lightAccent: ui.Hex("#6d62a8"),
			darkAccent:  ui.Hex("#9c93d4"),
		}
	case store.BadgeKindStreak:
		return badgeVisualSpec{
			defaultTilt: 5,
			defaultPos:  ui.Point{X: 62, Y: 20},
			shortTag:    "STREAK",
			lightSVG:    svgBadgeStreakLight,
			darkSVG:     svgBadgeStreakDark,
			lockedLight: svgBadgeStreakLockedLight,
			lockedDark:  svgBadgeStreakLockedDark,
			lightInk:    ui.Hex("#2d5e46"),
			darkInk:     ui.Hex("#a6d6be"),
			lightAccent: ui.Hex("#478567"),
			darkAccent:  ui.Hex("#78b899"),
		}
	case store.BadgeKindPublished:
		return badgeVisualSpec{
			defaultTilt: -5,
			defaultPos:  ui.Point{X: 118, Y: 9},
			textTopPad:  6,
			shortTag:    "POSTS",
			lightSVG:    svgBadgeTriLight,
			darkSVG:     svgBadgeTriDark,
			lockedLight: svgBadgeTriLockedLight,
			lockedDark:  svgBadgeTriLockedDark,
			lightInk:    ui.Hex("#7d4655"),
			darkInk:     ui.Hex("#e3b6c3"),
			lightAccent: ui.Hex("#a66375"),
			darkAccent:  ui.Hex("#c98b9d"),
		}
	default:
		return badgeVisualSpec{
			defaultTilt: 4,
			defaultPos:  ui.Point{X: 174, Y: 18},
			shortTag:    "PLANET",
			lightSVG:    svgBadgeCoinLight,
			darkSVG:     svgBadgeCoinDark,
			lockedLight: svgBadgeCoinLockedLight,
			lockedDark:  svgBadgeCoinLockedDark,
			lightInk:    ui.Hex("#454e61"),
			darkInk:     ui.Hex("#cfd6e3"),
			lightAccent: ui.Hex("#68738a"),
			darkAccent:  ui.Hex("#9aa4b8"),
		}
	}
}

func (a *App) writingBadges() []store.WritingBadge {
	return store.ComputeWritingBadges(a.activity, a.dashboard)
}

func (a *App) badgeTitle(kind store.WritingBadgeKind) string {
	switch kind {
	case store.BadgeKindActiveDays:
		return a.t("dashboard.badge.activeDays.title")
	case store.BadgeKindStreak:
		return a.t("dashboard.badge.streak.title")
	case store.BadgeKindPublished:
		return a.t("dashboard.badge.published.title")
	default:
		return a.t("dashboard.badge.planet.title")
	}
}

func (a *App) badgeStatText(b store.WritingBadge) string {
	switch b.Kind {
	case store.BadgeKindActiveDays:
		return a.tf("dashboard.badge.activeDays.stat", b.Value)
	case store.BadgeKindStreak:
		return a.tf("dashboard.badge.streak.stat", b.Value)
	case store.BadgeKindPublished:
		return a.tf("dashboard.badge.published.stat", b.Value)
	default:
		return a.tf("dashboard.badge.planet.stat", b.Value)
	}
}

func (a *App) badgeTooltip(b store.WritingBadge) string {
	title := a.badgeTitle(b.Kind)
	stat := a.badgeStatText(b)
	if b.NextGoal > 0 {
		return fmt.Sprintf("%s · %s (%d/%d) — %s", title, stat, b.Value, b.NextGoal, a.t("dashboard.badge.dragHint"))
	}
	return fmt.Sprintf("%s · %s — %s", title, stat, a.t("dashboard.badge.dragHint"))
}

func clampBadgePoint(pt ui.Point, maxX, maxY float32) ui.Point {
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	if pt.X < 0 {
		pt.X = 0
	} else if pt.X > maxX {
		pt.X = maxX
	}
	if pt.Y < 0 {
		pt.Y = 0
	} else if pt.Y > maxY {
		pt.Y = maxY
	}
	return pt
}

func badgePointsNear(a, b ui.Point) bool {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx >= -1 && dx <= 1 && dy >= -1 && dy <= 1
}

func (a *App) ensureBadgeDragOffset(b store.WritingBadge, maxX, maxY float32) *ui.Point {
	if a.badgeDragOffsets == nil {
		a.badgeDragOffsets = make(map[string]*ui.Point, 4)
	}
	pt, ok := a.badgeDragOffsets[b.ID]
	if !ok || pt == nil {
		initial := badgeVisualFor(b.Kind).defaultPos
		if saved, hasSaved := a.badgePositions[b.ID]; hasSaved {
			initial = saved
		}
		clamped := clampBadgePoint(initial, maxX, maxY)
		pt = &clamped
		a.badgeDragOffsets[b.ID] = pt
		return pt
	}
	if a.badgeDraggingID != b.ID {
		*pt = clampBadgePoint(*pt, maxX, maxY)
	}
	return pt
}

func (a *App) commitBadgePosition(b store.WritingBadge, live ui.Point, maxX, maxY float32) {
	clamped := clampBadgePoint(live, maxX, maxY)
	def := clampBadgePoint(badgeVisualFor(b.Kind).defaultPos, maxX, maxY)
	if badgePointsNear(clamped, def) {
		delete(a.badgePositions, b.ID)
		return
	}
	if a.badgePositions == nil {
		a.badgePositions = make(map[string]ui.Point, 4)
	}
	a.badgePositions[b.ID] = clamped
}

func (a *App) bringBadgeToFront(id string) {
	if idx := slices.Index(a.badgeZOrder, id); idx >= 0 {
		a.badgeZOrder = slices.Delete(a.badgeZOrder, idx, idx+1)
	}
	a.badgeZOrder = append(a.badgeZOrder, id)
}

func (a *App) badgeZIndex(id string, dragging bool) int {
	if dragging {
		return 40
	}
	if idx := slices.Index(a.badgeZOrder, id); idx >= 0 {
		return 10 + idx
	}
	return 5
}

func (a *App) hasCustomBadgePositions() bool {
	if len(a.badgePositions) == 0 {
		return false
	}
	for _, b := range a.writingBadges() {
		pt, ok := a.badgePositions[b.ID]
		if !ok {
			continue
		}
		if !badgePointsNear(pt, badgeVisualFor(b.Kind).defaultPos) {
			return true
		}
	}
	return false
}

func (a *App) resetBadgePositions() {
	a.badgePositions = nil
	a.badgeDragOffsets = nil
	a.badgeZOrder = nil
	a.badgeDraggingID = ""
	a.setStatus(a.t("dashboard.badge.resetDone"))
}

// viewDashboardBadgeTray renders the restrained, freely draggable micro-badge
// board to the right of the editorial date masthead, returning true when the
// floating badge board is expanded.
func (a *App) viewDashboardBadgeTray(c *ui.Context, availW float32) bool {
	badges := a.writingBadges()
	var unlocked []store.WritingBadge
	for _, b := range badges {
		if b.Unlocked {
			unlocked = append(unlocked, b)
		}
	}

	// Narrow layout, hidden state, or zero unlocked badges: show a quiet compact trophy pill.
	if a.badgesHidden || availW < 185 || len(unlocked) == 0 {
		a.badgeDraggingID = ""
		a.viewCompactBadgePill(c, len(unlocked), len(badges))
		return false
	}

	boardW := availW
	if boardW > 520 {
		boardW = 520
	}
	maxX := boardW - badgeTileSize
	maxY := badgeTrayHeight - badgeTileSize
	reduceMotion := c.Preferences().ReduceMotion

	ui.Box(c.Key("dash-badge-board")).Size(boardW, badgeTrayHeight).Children(func() {
		for _, b := range unlocked {
			badge := b
			spec := badgeVisualFor(badge.Kind)
			offset := a.ensureBadgeDragOffset(badge, maxX, maxY)
			bounds := ui.Rect{X: 0, Y: 0, W: maxX, H: maxY}

			btn := ui.ButtonBase(c.Key("dash-badge-"+badge.ID)).
				Label(a.badgeTitle(badge.Kind)).
				Size(badgeTileSize, badgeTileSize).
				Absolute().Left(0).Top(0).
				Cursor(ui.CursorGrab).
				Tooltip(a.badgeTooltip(badge)).
				Draggable(offset, ui.DraggableOptions{
					Bounds: &bounds,
				})

			dragging := btn.Dragging()
			hovered := btn.Hovered()
			tilt := spec.defaultTilt
			scale := float32(1.0)
			if dragging {
				if a.badgeDraggingID != badge.ID {
					a.badgeDraggingID = badge.ID
					a.bringBadgeToFront(badge.ID)
				}
				btn.Cursor(ui.CursorGrabbing).ZIndex(a.badgeZIndex(badge.ID, true))
				tilt = 0
				if !reduceMotion {
					scale = 1.10
				}
			} else {
				if a.badgeDraggingID == badge.ID {
					a.badgeDraggingID = ""
				}
				// Persist only settled positions so pointer moves do no disk I/O.
				a.commitBadgePosition(badge, *offset, maxX, maxY)
				if hovered && !reduceMotion {
					scale = 1.07
				}
				btn.ZIndex(a.badgeZIndex(badge.ID, false))
			}

			btn.Children(func() {
				face := ui.Box(c).Size(badgeTileSize, badgeTileSize).Rotate(tilt).Scale(scale, scale).Transition(motionMicroTransition)
				face.Children(func() {
					a.viewBadgeGraphic(c, badge, spec, badgeTileSize, false)
				})
			})

			if btn.Clicked() {
				a.openBadgeShowcaseByID(badge.ID)
			}
		}
	})
	return true
}

func (a *App) viewCompactBadgePill(c *ui.Context, unlockedCount, totalCount int) {
	pal := a.pal
	label := a.tf("dashboard.badge.compactLabel", unlockedCount, totalCount)
	tooltip := a.t("dashboard.badge.wallTooltip")
	if a.badgesHidden && unlockedCount > 0 {
		tooltip = a.t("dashboard.badge.showTooltip")
	}

	pill := ui.ButtonBase(c.Key("dash-badges-compact")).
		Label(label).
		Height(28).Padding(0, 10, 0, 9).Radius(14).
		Background(pal.prefsCard).Border(0.5, pal.prefsCardBorder).
		Shadow(0, 1, 3, 0, pal.prefsCardShadow).
		Center().Cursor(ui.CursorPointer).
		Tooltip(tooltip).
		Transition(rowHoverTransition)
	if pill.Hovered() {
		pill.Background(pal.hover)
	}
	pill.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			if a.badgesHidden && unlockedCount > 0 {
				ui.Icon(c, lucide.Eye()).Size(12.5, 12.5).TextColor(pal.prefsSecondary)
				ui.Text(c, a.t("dashboard.badge.expandAll")).
					Font(macPlanetFont).FontSize(11.5).FontWeight(500).
					TextColor(pal.prefsSecondary).NoWrap()
				return
			}
			tierKey, _, hasAny := writingTrophyRank(a.writingBadges())
			if bmp := trophyBitmapFor(tierKey); bmp != nil {
				img := ui.Image(c, bmp).Size(16, 16)
				if !hasAny {
					img.Grayscale().Opacity(0.55)
				}
			} else {
				ui.Icon(c, lucide.Trophy()).Size(12.5, 12.5).TextColor(pal.prefsMuted)
			}
			ui.Text(c, fmt.Sprintf("%d/%d", unlockedCount, totalCount)).
				Font(macPlanetFont).FontSize(11.5).FontWeight(500).
				FontFeatures("tnum").TextColor(pal.prefsSecondary).NoWrap()
		})
	})
	if pill.Clicked() {
		if a.badgesHidden && unlockedCount > 0 {
			a.badgesHidden = false
		} else {
			a.openBadgeShowcase(-1)
		}
	}
}

func (a *App) viewBadgeGraphic(c *ui.Context, b store.WritingBadge, spec badgeVisualSpec, size float32, forceLockedStyle bool) {
	pal := a.pal
	locked := !b.Unlocked || forceLockedStyle

	if bmp := medalBitmapFor(b.Kind); bmp != nil {
		ui.Box(c).Size(size, size).Children(func() {
			img := ui.Image(c, bmp).Absolute().Fill()
			if locked {
				img.Grayscale().Opacity(0.30)
				return
			}
			valText := fmt.Sprintf("%d", b.Value)
			if b.Value > 999 {
				valText = "999+"
			}
			pillH := float32(15)
			pillPadX := float32(4.5)
			fontSize := float32(9.5)
			if size >= 76 {
				pillH = 20
				pillPadX = 7
				fontSize = 11.5
			}
			ui.Box(c).Height(pillH).PaddingX(pillPadX).Radius(pillH/2).
				Absolute().Right(0).Bottom(0).Center().
				Background(pal.prefsCard).Border(0.5, pal.prefsCardBorder).
				Shadow(0, 1, 3, 0, pal.prefsCardShadow).Children(func() {
				ui.Text(c, valText).
					Font(macPlanetFont).FontSize(fontSize).FontWeight(700).
					FontFeatures("tnum").TextColor(pal.prefsInk).NoWrap()
			})
		})
		return
	}

	var svg *ui.SVG
	var ink ui.Color
	if locked {
		if pal.dark {
			svg = spec.lockedDark
			ink = pal.prefsMuted
		} else {
			svg = spec.lockedLight
			ink = pal.prefsMuted
		}
	} else {
		if pal.dark {
			svg = spec.darkSVG
			ink = spec.darkInk
		} else {
			svg = spec.lightSVG
			ink = spec.lightInk
		}
	}

	numSize := float32(13.5)
	tagSize := float32(6.5)
	topPad := spec.textTopPad
	if size >= 76 {
		numSize = 23
		tagSize = 9
		topPad = spec.textTopPad * 1.7
	} else if size >= 52 {
		numSize = 16
		tagSize = 7.5
		topPad = spec.textTopPad * 1.2
	}

	ui.Box(c).Size(size, size).Children(func() {
		ui.Image(c, svg).Absolute().Fill()
		ui.Column(c).Absolute().Fill().Center().Padding(topPad, 0, 0, 0).Gap(0).Children(func() {
			valText := fmt.Sprintf("%d", b.Value)
			if locked && b.Value == 0 {
				valText = "—"
			} else if b.Value > 999 {
				valText = "999+"
				numSize -= 2.5
			}
			ui.Text(c, valText).
				Font(macPlanetFont).FontSize(numSize).FontWeight(700).LetterSpacing(-0.02).
				FontFeatures("tnum").TextColor(ink).NoWrap()
			ui.Text(c, spec.shortTag).
				Font(macPlanetFont).FontSize(tagSize).FontWeight(600).LetterSpacing(0.04).
				TextColor(ink.Alpha(0.72)).NoWrap()
		})
	})
}

func badgeMaxTiers(kind store.WritingBadgeKind) int {
	if kind == store.BadgeKindPlanet {
		return 4
	}
	return 5
}

func (a *App) badgeWallTooltip(b store.WritingBadge) string {
	title := a.badgeTitle(b.Kind)
	stat := a.badgeStatText(b)
	tierText := a.t("dashboard.badge.locked")
	if b.Unlocked {
		tierText = fmt.Sprintf("Lv.%d", b.Tier)
	}
	if b.NextGoal > 0 {
		return fmt.Sprintf("%s · %s · %s · %s", title, tierText, stat, a.tf("dashboard.badge.nextGoal", b.Value, b.NextGoal))
	}
	return fmt.Sprintf("%s · %s · %s · %s", title, tierText, stat, a.t("dashboard.badge.maxTier"))
}

func (a *App) openBadgeShowcase(idx int) {
	badges := a.writingBadges()
	if idx < 0 || idx >= len(badges) {
		idx = 0
		for i, b := range badges {
			if b.Unlocked {
				idx = i
				break
			}
		}
	}
	a.badgeShowcaseIdx = idx
	a.resetBadgeSpin()
	a.badgeWallOpen = true
}

func (a *App) openBadgeShowcaseByID(id string) {
	badges := a.writingBadges()
	for i, b := range badges {
		if b.ID == id {
			a.openBadgeShowcase(i)
			return
		}
	}
	a.openBadgeShowcase(-1)
}

func (a *App) resetBadgeSpin() {
	a.badgeSpinY = 0
	a.badgeSpinX = 0
	a.badgeSpinDragging = false
	a.badgeSpinJump = true
}

func (a *App) stepBadgeShowcase(delta, total int) {
	if total <= 0 {
		return
	}
	a.badgeShowcaseIdx = (a.badgeShowcaseIdx + delta%total + total) % total
	a.resetBadgeSpin()
}

func badgeAchievementCode(b store.WritingBadge) string {
	prefix := "SITE"
	switch b.Kind {
	case store.BadgeKindActiveDays:
		prefix = "DAYS"
	case store.BadgeKindStreak:
		prefix = "STRK"
	case store.BadgeKindPublished:
		prefix = "PUBL"
	}
	if !b.Unlocked {
		return fmt.Sprintf("KP-%s-00", prefix)
	}
	return fmt.Sprintf("KP-%s-L%d-%02d", prefix, b.Tier, b.Value)
}

func (a *App) badgeEncourageText(b store.WritingBadge) string {
	if !b.Unlocked {
		if b.NextGoal > 0 {
			return a.tf("dashboard.badge.nextGoal", b.Value, b.NextGoal)
		}
		return a.t("dashboard.badge.locked")
	}
	if b.NextGoal > 0 {
		return a.badgeStatText(b) + " · " + a.tf("dashboard.badge.nextGoal", b.Value, b.NextGoal)
	}
	return a.badgeStatText(b) + " · " + a.t("dashboard.badge.maxTier")
}

func normalizeAngle180(deg float32) float32 {
	d := float32(math.Mod(float64(deg), 360))
	if d > 180 {
		d -= 360
	} else if d < -180 {
		d += 360
	}
	return d
}

func (a *App) viewBadgeWallModal(c *ui.Context) {
	if !a.badgeWallOpen {
		if a.badgeWallWasOpen {
			a.badgeWallWasOpen = false
			a.badgeWallTrigger.Focus(c)
		}
		return
	}
	a.badgeWallWasOpen = true

	pal := a.pal
	badges := a.writingBadges()
	if len(badges) == 0 {
		a.badgeWallOpen = false
		return
	}
	if a.badgeShowcaseIdx < 0 || a.badgeShowcaseIdx >= len(badges) {
		a.badgeShowcaseIdx = 0
	}
	unlockedCount := 0
	for _, b := range badges {
		if b.Unlocked {
			unlockedCount++
		}
	}
	trophyTier, trophyTitleKey, hasAnyBadge := writingTrophyRank(badges)
	reduceMotion := c.Preferences().ReduceMotion
	cur := badges[a.badgeShowcaseIdx]
	spec := badgeVisualFor(cur.Kind)
	accent := spec.lightAccent
	if pal.dark {
		accent = spec.darkAccent
	}
	code := badgeAchievementCode(cur)

	backdropColor := ui.RGBA(255, 255, 255, 0.92)
	if pal.dark {
		backdropColor = ui.RGBA(18, 19, 22, 0.92)
	}

	ui.DialogBase(c.Key("badge-showcase-dialog"), &a.badgeWallOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(backdropColor).Transition(ui.ElementTransition{
			Duration:     motionOverlayDuration,
			ExitDuration: motionMicroDuration,
			Ease:         motionEaseOut,
			Enter:        &ui.Motion{Opacity: 0},
			Exit:         &ui.Motion{Opacity: 0},
		})

		// Keyboard navigation across achievements (Left/Right arrows).
		if panel.OverlayShortcut(0, ui.KeyLeft) {
			a.stepBadgeShowcase(-1, len(badges))
			cur = badges[a.badgeShowcaseIdx]
			spec = badgeVisualFor(cur.Kind)
			code = badgeAchievementCode(cur)
		}
		if panel.OverlayShortcut(0, ui.KeyRight) {
			a.stepBadgeShowcase(1, len(badges))
			cur = badges[a.badgeShowcaseIdx]
			spec = badgeVisualFor(cur.Kind)
			code = badgeAchievementCode(cur)
		}

		panel.Fill().Center().Children(func() {
			// Top-right standalone close button, offset below the hidden
			// titlebar caption strip so it cannot be misclicked as window Close.
			closeTop := float32(22)
			if bar := c.TitleBar(); bar.Height > 0 || bar.Right > 0 {
				closeTop = a.topBarHeight(c) + 20
			}
			closeBg := pal.prefsCard.Alpha(0.85)
			closeLabel := a.t("dashboard.badge.closeDetail")
			closeBtn := ui.ButtonBase(c.Key("badge-showcase-close")).
				Label(closeLabel).
				Absolute().Top(closeTop).Right(24).Height(32).Padding(0, 12, 0, 10).Radius(8).Center().
				Border(0.5, pal.prefsCardBorder).Cursor(ui.CursorPointer).
				Tooltip(closeLabel).Transition(motionMicroTransition)
			switch {
			case closeBtn.Pressed():
				closeBtn.Background(pal.active)
			case closeBtn.Hovered() || closeBtn.FocusVisible():
				closeBtn.Background(pal.hover)
			default:
				closeBtn.Background(closeBg)
			}
			closeBtn.Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, lucide.X()).Size(14, 14).TextColor(pal.prefsInk)
					ui.Text(c, closeLabel).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.prefsInk).NoWrap()
				})
			})
			if closeBtn.Clicked() {
				a.badgeWallOpen = false
			}

			// Centered frameless two-column focal showcase.
			ui.Row(c.Key("badge-showcase-content")).
				MaxWidth(780).Padding(24, 32, 24, 32).Gap(48).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				// Left column: 3D interactive medallion stage + hover/focus-revealed arrows.
				ui.Column(c).AlignItems(ui.Center).Gap(18).Shrink(0).Children(func() {
					stage := ui.Box(c.Key("badge-showcase-stage")).
						Size(316, 248).Center().Focusable().FocusRing(false)
					showNav := len(badges) > 1 && !a.badgeSpinDragging &&
						(stage.Hovered() || stage.FocusVisible())

					stage.Children(func() {
						// Central 3D interactive medallion (press and drag to inspect in 3D).
						const medallionSize = float32(204)
						medallion := ui.Box(c.Key("badge-showcase-medallion")).
							Size(medallionSize, medallionSize).Center().Cursor(ui.CursorGrab)

						if reduceMotion {
							a.badgeSpinY = 0
							a.badgeSpinX = 0
							a.badgeSpinDragging = false
						} else {
							dx, dy, dragged := medallion.Dragged()
							if dragged {
								a.badgeSpinDragging = true
								a.badgeSpinY += dx * 0.65
								a.badgeSpinX -= dy * 0.45
								if a.badgeSpinX > 28 {
									a.badgeSpinX = 28
								} else if a.badgeSpinX < -28 {
									a.badgeSpinX = -28
								}
							} else if a.badgeSpinDragging && !medallion.Pressed() {
								// Snap softly to nearest front (0°) or back (180°) face.
								a.badgeSpinDragging = false
								snapped := float32(math.Round(float64(a.badgeSpinY)/180.0)) * 180.0
								a.badgeSpinY = snapped
								a.badgeSpinX = 0
							}
							if a.badgeSpinDragging || medallion.Pressed() {
								medallion.Cursor(ui.CursorGrabbing)
							}
						}

						var renderY, renderX float32
						if reduceMotion {
							renderY, renderX = 0, 0
						} else if a.badgeSpinJump || a.badgeSpinDragging {
							renderY = medallion.Jump("badge-spin-y", a.badgeSpinY)
							renderX = medallion.Jump("badge-spin-x", a.badgeSpinX)
							a.badgeSpinJump = false
						} else {
							springOpts := ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.16}
							renderY = medallion.Spring("badge-spin-y", a.badgeSpinY, springOpts)
							renderX = medallion.Spring("badge-spin-x", a.badgeSpinX, springOpts)
						}

						normY := normalizeAngle180(renderY)
						showingBack := !reduceMotion && math.Abs(float64(normY)) > 90
						sinY := float32(math.Sin(float64(normY) * math.Pi / 180.0))
						sinX := float32(math.Sin(float64(renderX) * math.Pi / 180.0))
						edgeShiftX := -sinY * 10.5
						edgeShiftY := sinX * 5.0

						medallion.Children(func() {
							// Subtle ambient glow under unlocked badge.
							if cur.Unlocked {
								ui.Box(c).Absolute().Size(medallionSize+12, medallionSize+12).
									PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
									alpha := float32(0.14)
									if pal.dark {
										alpha = 0.22
									}
									p.FillRadialGradient(r, ui.RadialGradient{
										Center: ui.Point{X: 0.5, Y: 0.5},
										Radius: r.W * 0.5,
										Stops: []ui.GradientStop{
											{At: 0, Color: accent.Alpha(alpha)},
											{At: 0.65, Color: accent.Alpha(alpha * 0.25)},
											{At: 1, Color: ui.Transparent},
										},
									}, r.W/2)
								})
							}

							// 7-layer metallic silhouette extrusion behind the active face for solid 3D edge thickness.
							if !reduceMotion && (math.Abs(float64(edgeShiftX)) > 0.25 || math.Abs(float64(edgeShiftY)) > 0.25) {
								if rimBmp := medalRimBitmapFor(cur.Kind); rimBmp != nil {
									const layers = 7
									for i := layers; i >= 1; i-- {
										frac := float32(i) / float32(layers)
										layerOpacity := float32(0.95 - 0.28*frac)
										rimLayer := ui.Box(c).Absolute().ZIndex(0).Size(medallionSize, medallionSize).Center().
											Translate(edgeShiftX*frac, edgeShiftY*frac+0.8*frac).
											RotateX(renderX).RotateY(renderY).Perspective(840).
											Opacity(layerOpacity).PassThrough()
										if !cur.Unlocked {
											rimLayer.Grayscale().Opacity(0.38)
										}
										rimLayer.Children(func() {
											ui.Image(c, rimBmp).Size(medallionSize, medallionSize)
										})
									}
								}
							}

							// Active 3D badge face (strictly single-sided to prevent 90° backface bleed).
							face := ui.Box(c.Key("badge-showcase-face")).
								ZIndex(2).Size(medallionSize, medallionSize).Center()
							if !reduceMotion {
								face.RotateX(renderX).RotateY(renderY).Perspective(840)
							}
							face.Children(func() {
								if showingBack {
									// Silhouette-matched brushed metallic back face, reverse-mirrored so engraving reads normally.
									ui.Box(c).Size(medallionSize, medallionSize).Center().Scale(-1, 1).Children(func() {
										if backBmp := medalBackBitmapFor(cur.Kind, pal.dark); backBmp != nil {
											img := ui.Image(c, backBmp).Absolute().Fill().ZIndex(0)
											if !cur.Unlocked {
												img.Grayscale().Opacity(0.45)
											}
										}
										ui.Column(c).ZIndex(1).Center().Gap(6).Padding(24).Children(func() {
											ui.Text(c, "KINPAGE").Font(macPlanetFont).FontSize(11).FontWeight(600).
												LetterSpacing(0.14).TextColor(pal.prefsMuted)
											ui.Text(c, a.badgeTitle(cur.Kind)).Font(macPlanetFont).FontSize(14).FontWeight(600).
												TextColor(pal.prefsInk).NoWrap()
											ui.Text(c, code).Font(macPlanetFont).FontSize(11).FontFeatures("tnum").
												TextColor(pal.prefsSecondary)
										})
									})
								} else {
									a.viewBadgeGraphic(c, cur, spec, medallionSize, !cur.Unlocked)
									// Subtle dynamic specular sheen shifting with 3D rotation angle.
									if !reduceMotion && cur.Unlocked && (math.Abs(float64(normY)) > 1 || math.Abs(float64(renderX)) > 1) {
										sheenX := 0.5 + sinY*0.35
										ui.Box(c).Absolute().Size(medallionSize-16, medallionSize-16).Radius((medallionSize - 16) / 2).
											Clip().PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
											p.FillRadialGradient(r, ui.RadialGradient{
												Center: ui.Point{X: sheenX, Y: 0.35},
												Radius: r.W * 0.55,
												Stops: []ui.GradientStop{
													{At: 0, Color: ui.RGBA(255, 255, 255, 0.24)},
													{At: 0.55, Color: ui.RGBA(255, 255, 255, 0.05)},
													{At: 1, Color: ui.Transparent},
												},
											}, r.W/2)
										})
									}
									if !cur.Unlocked {
										ui.Box(c).Size(32, 32).Radius(16).Absolute().Right(14).Bottom(14).Center().
											Background(pal.prefsCard).Border(0.5, pal.prefsCardBorder).Children(func() {
											ui.Icon(c, lucide.Lock()).Size(15, 15).TextColor(pal.prefsMuted)
										})
									}
								}
							})
						})

						// Hover / focus-revealed circular prev/next navigation buttons.
						if showNav {
							prevLabel := "上一枚成就"
							nextLabel := "下一枚成就"
							if a.locale == LocaleEn {
								prevLabel = "Previous achievement"
								nextLabel = "Next achievement"
							} else if a.locale == LocaleZhTW {
								prevLabel = "上一枚成就"
								nextLabel = "下一枚成就"
							}
							renderNavArrow := func(key, aria string, icon *ui.SVG, isLeft bool, onClick func()) {
								btn := ui.ButtonBase(c.Key(key)).Label(aria).
									Absolute().Top(106).Size(36, 36).Radius(18).Center().
									Border(0.5, pal.prefsCardBorder).
									Shadow(0, 2, 8, 0, pal.prefsCardShadow).
									Cursor(ui.CursorPointer).Tooltip(aria).
									Transition(ui.ElementTransition{
										Duration:     150 * time.Millisecond,
										ExitDuration: motionMicroDuration,
										Ease:         motionEaseOut,
										Colors:       true,
										Enter:        &ui.Motion{Opacity: 0},
										Exit:         &ui.Motion{Opacity: 0},
									})
								if isLeft {
									btn.Left(4)
								} else {
									btn.Right(4)
								}
								switch {
								case btn.Pressed():
									btn.Background(pal.active)
								case btn.Hovered() || btn.FocusVisible():
									btn.Background(pal.hover)
								default:
									btn.Background(pal.prefsCard)
								}
								btn.Children(func() {
									ui.Icon(c, icon).Size(16, 16).TextColor(pal.prefsInk)
								})
								if btn.Clicked() {
									onClick()
								}
							}
							renderNavArrow("badge-showcase-prev", prevLabel, lucide.ChevronLeft(), true, func() {
								a.stepBadgeShowcase(-1, len(badges))
							})
							renderNavArrow("badge-showcase-next", nextLabel, lucide.ChevronRight(), false, func() {
								a.stepBadgeShowcase(1, len(badges))
							})
						}
					})

					// Restrained pagination dots below the badge.
					if len(badges) > 1 {
						ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
							for i, b := range badges {
								idx := i
								isCur := idx == a.badgeShowcaseIdx
								dotSize := float32(6)
								dotColor := pal.prefsMuted.Alpha(0.28)
								if isCur {
									dotSize = 7
									dotColor = pal.prefsInk
								}
								dot := ui.ButtonBase(c.Key(fmt.Sprintf("badge-dot-%d", idx))).
									Label(a.badgeTitle(b.Kind)).Size(16, 16).Center().
									Cursor(ui.CursorPointer).Tooltip(a.badgeTitle(b.Kind))
								dot.Children(func() {
									ui.Box(c).Size(dotSize, dotSize).Radius(dotSize / 2).Background(dotColor).Transition(motionMicroTransition)
								})
								if dot.Clicked() {
									a.badgeShowcaseIdx = idx
									a.resetBadgeSpin()
								}
							}
						})
					}
				})

				// Right column: Editorial title, encouragement, metadata columns, and circular actions.
				ui.Column(c).Width(340).MinWidth(0).Gap(18).AlignItems(ui.Start).Children(func() {
					// Subtle trophy rank eyebrow.
					ui.Row(c).AlignItems(ui.Center).Gap(8).Tooltip(a.t("dashboard.badge.wallSubtitle")).Children(func() {
						if bmp := trophyBitmapFor(trophyTier); bmp != nil {
							img := ui.Image(c, bmp).Size(22, 22)
							if !hasAnyBadge {
								img.Grayscale().Opacity(0.45)
							}
						}
						ui.Text(c, a.t(trophyTitleKey)).Font(macPlanetFont).FontSize(12).FontWeight(600).TextColor(pal.prefsSecondary)
						ui.Text(c, fmt.Sprintf("%d / %d", unlockedCount, len(badges))).
							Font(macPlanetFont).FontSize(11).FontWeight(600).FontFeatures("tnum").
							TextColor(pal.prefsMuted)
					})

					// Title + description block.
					ui.Column(c).Gap(8).AlignSelf(ui.Stretch).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(10).Wrap().Children(func() {
							ui.Text(c, a.badgeTitle(cur.Kind)).
								Font(macPlanetFont).FontSize(26).FontWeight(700).LetterSpacing(-0.02).
								TextColor(pal.prefsInk)
							tierLabel := a.t("dashboard.badge.locked")
							tierBg := pal.hover
							tierFg := pal.prefsMuted
							if cur.Unlocked {
								tierLabel = fmt.Sprintf("Lv.%d", cur.Tier)
								tierBg = accent.Alpha(0.14)
								tierFg = accent
							}
							ui.Box(c).Padding(2, 8, 2, 8).Radius(10).Background(tierBg).Children(func() {
								ui.Text(c, tierLabel).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(tierFg).NoWrap()
							})
						})
						ui.Text(c, a.badgeEncourageText(cur)).
							Font(macPlanetFont).FontSize(14).TextColor(pal.prefsSecondary)
					})

					// Two-column metadata (progress & achievement code), matching reference layout.
					progressLabel := "当前进度"
					codeLabel := "成就编号"
					if a.locale == LocaleEn {
						progressLabel = "Progress"
						codeLabel = "Achievement ID"
					} else if a.locale == LocaleZhTW {
						progressLabel = "目前進度"
						codeLabel = "成就編號"
					}
					progressValue := a.badgeStatText(cur)
					if cur.Unlocked && cur.NextGoal == 0 {
						progressValue = a.t("dashboard.badge.maxTier")
					}
					ui.Row(c).Gap(32).Padding(4, 0, 4, 0).Children(func() {
						ui.Column(c).Gap(4).Children(func() {
							ui.Text(c, progressLabel).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.prefsInk)
							ui.Text(c, progressValue).Font(macPlanetFont).FontSize(13).FontFeatures("tnum").TextColor(pal.prefsMuted)
						})
						ui.Column(c).Gap(4).Children(func() {
							ui.Text(c, codeLabel).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.prefsInk)
							ui.Text(c, code).Font(macPlanetFont).FontSize(13).FontFeatures("tnum").TextColor(pal.prefsMuted)
						})
					})

					// Bottom circular icon action buttons (Copy / Year Review / Toggle Desk / Reset Layout).
					renderCircleAction := func(key, label string, icon *ui.SVG, primary bool) bool {
						btn := ui.ButtonBase(c.Key(key)).Label(label).
							Size(40, 40).Radius(20).Center().
							Cursor(ui.CursorPointer).Tooltip(label).
							Transition(motionMicroTransition)
						var fg ui.Color
						if primary {
							fg = pal.prefsCanvas
							switch {
							case btn.Pressed():
								btn.Background(pal.prefsInk.Alpha(0.76))
							case btn.Hovered() || btn.FocusVisible():
								btn.Background(pal.prefsInk.Alpha(0.86))
							default:
								btn.Background(pal.prefsInk)
							}
						} else {
							fg = pal.prefsInk
							btn.Border(0.5, pal.prefsCardBorder)
							switch {
							case btn.Pressed():
								btn.Background(pal.active)
							case btn.Hovered() || btn.FocusVisible():
								btn.Background(pal.hover)
							default:
								btn.Background(pal.prefsCard)
							}
						}
						btn.Children(func() {
							ui.Icon(c, icon).Size(17, 17).TextColor(fg)
						})
						return btn.Clicked()
					}

					ui.Row(c).AlignItems(ui.Center).Gap(12).Padding(4, 0, 0, 0).Children(func() {
						copyLabel := a.t("common.copy")
						if renderCircleAction("badge-showcase-copy", copyLabel, lucide.Copy(), true) {
							summary := strings.TrimSpace(fmt.Sprintf("%s · %s (%s)", a.badgeTitle(cur.Kind), a.badgeEncourageText(cur), code))
							a.copyToClipboard(c, summary, a.tf("status.copiedValue", a.badgeTitle(cur.Kind)))
						}
						if renderCircleAction("badge-wall-year-review", a.t("yearReview.openBtn"), lucide.Sparkles(), true) {
							a.badgeWallOpen = false
							a.yearReviewScroll = ui.ScrollState{}
							a.yearReviewOpen = true
						}
						if !reduceMotion {
							flipLabel := "翻转背面"
							if a.locale == LocaleEn {
								flipLabel = "Flip badge"
							} else if a.locale == LocaleZhTW {
								flipLabel = "翻轉背面"
							}
							if renderCircleAction("badge-showcase-flip", flipLabel, lucide.RotateCw(), false) {
								a.badgeSpinX = 0
								if math.Abs(float64(normalizeAngle180(a.badgeSpinY))) > 90 {
									a.badgeSpinY = 0
								} else {
									a.badgeSpinY = 180
								}
							}
						}
						toggleLabel := a.t("dashboard.badge.hideOnDesk")
						toggleIcon := lucide.EyeOff()
						if a.badgesHidden {
							toggleLabel = a.t("dashboard.badge.showOnDesk")
							toggleIcon = lucide.Eye()
						}
						toggleBtn := ui.ButtonBase(c.Key("badge-wall-toggle")).Label(toggleLabel).
							Height(36).Padding(0, 12, 0, 10).Radius(18).Center().
							Border(0.5, pal.prefsCardBorder).
							Cursor(ui.CursorPointer).Tooltip(toggleLabel).
							Transition(motionMicroTransition)
						switch {
						case toggleBtn.Pressed():
							toggleBtn.Background(pal.active)
						case toggleBtn.Hovered() || toggleBtn.FocusVisible():
							toggleBtn.Background(pal.hover)
						default:
							toggleBtn.Background(pal.prefsCard)
						}
						toggleBtn.Children(func() {
							ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
								ui.Icon(c, toggleIcon).Size(15, 15).TextColor(pal.prefsInk).Shrink(0)
								ui.Text(c, toggleLabel).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.prefsInk).NoWrap()
							})
						})
						if toggleBtn.Clicked() {
							a.badgesHidden = !a.badgesHidden
						}
						if a.hasCustomBadgePositions() {
							if renderCircleAction("badge-wall-reset", a.t("dashboard.badge.resetLayout"), lucide.RotateCcw(), false) {
								a.resetBadgePositions()
							}
						}
					})
				})
			})
		})
	})
}
