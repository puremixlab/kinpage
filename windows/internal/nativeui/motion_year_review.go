package nativeui

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/store"
)

type yearReviewSummary struct {
	ActiveDays     int
	BestStreak     int
	TotalActions   int
	PublishedCount int
	DraftCount     int
	SiteCount      int
	TotalWords     int
	LongestTitle   string
	LongestWords   int
}

func (a *App) computeYearReview() yearReviewSummary {
	badges := a.writingBadges()
	var s yearReviewSummary
	s.PublishedCount = len(a.dashboard.RecentArticles)
	if len(a.articles) > s.PublishedCount {
		s.PublishedCount = len(a.articles)
	}
	s.DraftCount = len(a.dashboard.RecentDrafts)
	s.SiteCount = a.dashboard.SiteCount
	if len(a.sites) > s.SiteCount {
		s.SiteCount = len(a.sites)
	}
	for _, b := range badges {
		switch b.Kind {
		case store.BadgeKindActiveDays:
			s.ActiveDays = b.Value
		case store.BadgeKindStreak:
			s.BestStreak = b.Value
		case store.BadgeKindPublished:
			if b.Value > s.PublishedCount {
				s.PublishedCount = b.Value
			}
		}
	}
	for _, act := range a.activity {
		s.TotalActions += act.Articles + act.Drafts
	}
	for _, art := range a.dashboard.RecentArticles {
		key := "art:" + art.SiteID + ":" + art.ID
		wc := 0
		if a.articleWordCounts != nil {
			wc = a.articleWordCounts[key]
		}
		s.TotalWords += wc
		if wc > s.LongestWords {
			s.LongestWords = wc
			s.LongestTitle = a.fallbackTitle(art.Title)
		}
	}
	if s.LongestTitle == "" && len(a.dashboard.RecentArticles) > 0 {
		s.LongestTitle = a.fallbackTitle(a.dashboard.RecentArticles[0].Title)
	}
	return s
}

func yearReviewActiveChapter(scrollY, maxY float32) int {
	if maxY <= 1 {
		if scrollY > 120 {
			return 1
		}
		return 0
	}
	ratio := scrollY / maxY
	switch {
	case ratio < 0.25:
		return 0
	case ratio < 0.55:
		return 1
	case ratio < 0.85:
		return 2
	default:
		return 3
	}
}

// viewYearReviewModal renders a purely local, scroll-storytelling annual
// writing retrospective with 4 sequential narrative chapters and live chapter
// progress tracking.
func (a *App) viewYearReviewModal(c *ui.Context) {
	if !a.yearReviewOpen {
		return
	}
	pal := a.pal
	summary := a.computeYearReview()
	badges := a.writingBadges()
	trophyTier, trophyTitleKey, hasAnyBadge := writingTrophyRank(badges)
	unlocked := 0
	for _, b := range badges {
		if b.Unlocked {
			unlocked++
		}
	}

	chapters := []string{
		a.t("yearReview.ch1"),
		a.t("yearReview.ch2"),
		a.t("yearReview.ch3"),
		a.t("yearReview.ch4"),
	}
	activeCh := yearReviewActiveChapter(a.yearReviewScroll.Y, a.yearReviewScroll.MaxY)

	macSheet(c, &a.yearReviewOpen, macSheetProps{
		Title:        a.t("yearReview.title"),
		Width:        520,
		HideFooter:   true,
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		// Interactive sticky chapter indicator bar driven by scroll position and click navigation.
		ui.Row(c.Key("yr-chapter-bar")).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
			chapterTargets := [4]float32{0, 0.34, 0.68, 1.0}
			for i, ch := range chapters {
				idx := i
				isCur := idx == activeCh
				bg := pal.hover.Alpha(0.55)
				fg := pal.prefsMuted
				if isCur {
					bg = pal.prefsInk
					fg = pal.prefsCard
				}
				btn := ui.ButtonBase(c.Key(fmt.Sprintf("yr-ch-%d", idx))).Label(ch).
					Grow(1).Padding(4, 8, 4, 8).Radius(6).Center().
					Cursor(ui.CursorPointer).Transition(motionMicroTransition)
				if !isCur {
					switch {
					case btn.Pressed():
						bg = pal.active
					case btn.Hovered():
						bg = pal.hover
					}
				}
				btn.Background(bg).Children(func() {
					ui.Text(c, ch).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(fg).NoWrap()
				})
				if btn.Clicked() && a.yearReviewScroll.MaxY > 0 {
					a.yearReviewScroll.Y = a.yearReviewScroll.MaxY * chapterTargets[idx]
				}
			}
		})

		ui.Scroll(c.Key("yr-story-scroll")).TrackScroll(&a.yearReviewScroll).Height(380).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).AlignSelf(ui.Stretch).Gap(14).Padding(2, 2, 16, 2).Children(func() {
				chapterCard := func(idx int, eyebrow, headline, body string, visual func()) {
					isCur := idx == activeCh
					border := pal.prefsCardBorder
					if isCur {
						border = pal.prefsInk.Alpha(0.28)
					}
					ui.Column(c.Key(fmt.Sprintf("yr-card-%d", idx))).
						AlignSelf(ui.Stretch).Padding(18, 20, 18, 20).Gap(8).Radius(12).
						Background(pal.prefsCard).Border(0.5, border).
						Shadow(0, 3, 10, 0, pal.prefsCardShadow).
						Transition(ui.ElementTransition{
							Animation: &ui.Animation{Duration: motionEnterDuration, Delay: time.Duration(idx) * 40 * time.Millisecond},
							Enter:     &ui.Motion{Opacity: 0, Y: 10},
						}).Children(func() {
						ui.Text(c, eyebrow).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.prefsMuted)
						ui.Text(c, headline).Font(macPlanetFont).FontSize(20).FontWeight(600).LetterSpacing(-0.02).TextColor(pal.prefsInk)
						if visual != nil {
							visual()
						}
						ui.Text(c, body).Font(macPlanetFont).FontSize(13).TextColor(pal.prefsSecondary)
					})
				}

				chapterCard(
					0,
					"01 · "+chapters[0],
					a.tf("yearReview.ch1Headline", summary.ActiveDays),
					a.tf("yearReview.ch1Body", summary.SiteCount, summary.PublishedCount, summary.DraftCount),
					nil,
				)

				chapterCard(
					1,
					"02 · "+chapters[1],
					a.tf("yearReview.ch2Headline", summary.BestStreak),
					a.tf("yearReview.ch2Body", summary.TotalActions),
					nil,
				)

				longestLine := a.t("yearReview.ch3NoArticle")
				if strings.TrimSpace(summary.LongestTitle) != "" {
					longestLine = a.tf("yearReview.ch3Body", summary.LongestTitle, a.formatWordCount(summary.LongestWords))
				}
				chapterCard(
					2,
					"03 · "+chapters[2],
					a.tf("yearReview.ch3Headline", a.formatWordCount(summary.TotalWords)),
					longestLine,
					nil,
				)

				chapterCard(
					3,
					"04 · "+chapters[3],
					a.t(trophyTitleKey),
					a.tf("yearReview.ch4Body", unlocked, len(badges)),
					func() {
						ui.Row(c).AlignItems(ui.Center).Gap(12).Padding(4, 0, 2, 0).Children(func() {
							if bmp := trophyBitmapFor(trophyTier); bmp != nil {
								img := ui.Image(c, bmp).Size(52, 52)
								if !hasAnyBadge {
									img.Grayscale().Opacity(0.45)
								}
							} else {
								ui.Icon(c, lucide.Trophy()).Size(32, 32).TextColor(pal.prefsMuted)
							}
							ui.Column(c).Gap(3).Children(func() {
								ui.Text(c, fmt.Sprintf("%d / %d", unlocked, len(badges))).
									Font(macPlanetFont).FontSize(16).FontWeight(600).FontFeatures("tnum").TextColor(pal.prefsInk)
								ui.Text(c, a.t("yearReview.localOnlyNote")).Font(macPlanetFont).FontSize(11).TextColor(pal.prefsMuted)
							})
						})
					},
				)
			})
		})
	})
}
