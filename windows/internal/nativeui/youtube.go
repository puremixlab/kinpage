package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/preview"
)

func (a *App) viewYouTubeCard(c *ui.Context, key string, seg preview.YouTubeSegment, pal macPalette) {
	if a.imgLoader == nil {
		a.imgLoader = newImageLoader()
	}
	thumbURL := fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", seg.VideoID)
	thumb := a.imgLoader.PeekAsync(thumbURL, a.invalidateWindow)

	title := strings.TrimSpace(seg.Title)
	if title == "" {
		title = a.t("reader.youtubeVideo")
	}
	shortLink := "youtu.be/" + seg.VideoID
	ariaLabel := title + " · " + shortLink

	card := ui.ButtonBase(c.Key(key+"-yt")).Label(ariaLabel).
		AlignSelf(ui.Stretch).Justify(ui.Start).AlignItems(ui.Stretch).
		Radius(10).Background(pal.prefsCard).
		Border(0.5, pal.prefsCardBorder).Shadow(0, 2, 8, 0, pal.prefsCardShadow).
		Clip().Cursor(ui.CursorPointer).Tooltip(seg.WatchURL).
		Transition(motionMicroTransition)

	hovered := card.Hovered() || card.FocusVisible()
	if card.Pressed() {
		card.Border(0.5, pal.accent.Alpha(0.75))
	} else if hovered {
		card.Border(0.5, pal.accent.Alpha(0.55))
	}

	card.Children(func() {
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Children(func() {
			// Non-interactive #YouTube video badge strip above the preview stage.
			ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				Padding(7, 12, 7, 12).Background(pal.prefsCard).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(ui.Hex("#ff3b30")).Shrink(0)
					ui.Text(c, "#YouTube").Font(macPlanetFont).FontSize(11.5).FontWeight(600).
						TextColor(pal.prefsMuted).NoWrap()
				})
				ui.Text(c, a.t("reader.youtubeVideo")).Font(macPlanetFont).FontSize(11).
					TextColor(pal.prefsMuted).NoWrap()
			})
			prefsHairlineH(c, pal)

			// 16:9 widescreen preview stage with async thumbnail and centered play cue.
			ui.Box(c).AlignSelf(ui.Stretch).Height(248).Background(ui.Hex("#141519")).Center().Clip().Children(func() {
				if thumb != nil {
					ui.Image(c, thumb).Absolute().Fill().Fit(ui.Cover)
					// Subtle scrim so the play button remains legible over bright frames.
					scrimAlpha := float32(0.24)
					if hovered {
						scrimAlpha = 0.14
					}
					ui.Box(c).Absolute().Fill().Background(ui.RGBA(0, 0, 0, scrimAlpha))
				}

				// Centered play button.
				playBg := ui.RGBA(0, 0, 0, 0.62)
				if hovered {
					playBg = pal.accent.Alpha(0.92)
				}
				ui.Box(c).Size(54, 54).Radius(27).Background(playBg).
					Border(0.5, ui.RGBA(255, 255, 255, 0.28)).Center().Children(func() {
					ui.Icon(c, lucide.Play()).Size(22, 22).TextColor(ui.Hex("#ffffff")).Translate(1.5, 0)
				})
			})

			// Footer strip with title, short link, and external playback cue.
			ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				Padding(10, 14, 10, 14).Gap(12).Background(pal.prefsCard).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, title).Font(macPlanetFont).FontSize(13).FontWeight(600).
						TextColor(pal.prefsInk).MaxLines(1).Ellipsis("…")
					ui.Text(c, shortLink).Font(macPlanetFont).FontSize(11.5).
						TextColor(pal.prefsMuted).MaxLines(1).Ellipsis("…")
				})
				openColor := pal.secondary
				if hovered {
					openColor = pal.accent
				}
				ui.Row(c).AlignItems(ui.Center).Gap(5).Shrink(0).Children(func() {
					ui.Text(c, a.t("reader.openVideo")).Font(macPlanetFont).FontSize(12).FontWeight(500).
						TextColor(openColor).NoWrap()
					ui.Icon(c, lucide.ExternalLink()).Size(13, 13).TextColor(openColor)
				})
			})
		})
	})

	if card.Clicked() {
		a.openSiteURL(c, seg.WatchURL)
	}
}
