package nativeui

import (
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

const (
	calendarLayoutCount  = 16
	calendarDisplayFont  = "Georgia"
	calendarSerifCNFont  = "SimSun"
	calendarBrushCNFont  = "KaiTi"
	calendarEnglishMonth = "JANUARY,FEBRUARY,MARCH,APRIL,MAY,JUNE,JULY,AUGUST,SEPTEMBER,OCTOBER,NOVEMBER,DECEMBER"
)

var (
	calendarMonthNames = strings.Split(calendarEnglishMonth, ",")

	// Delicate organic hand-drawn horizon curves swept behind the open desk canvas.
	svgCalendarCurveLight = [4]*ui.SVG{
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 64 C210 38, 390 82, 600 44 C790 12, 950 58, 1108 36" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 34 C230 64, 440 16, 660 48 C840 74, 980 28, 1108 54" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 48 C240 20, 410 74, 560 56 C710 38, 890 16, 1108 52" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 42 C280 22, 520 68, 760 36 C910 18, 1020 50, 1108 34" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
	}
	svgCalendarCurveDark = [4]*ui.SVG{
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 64 C210 38, 390 82, 600 44 C790 12, 950 58, 1108 36" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 34 C230 64, 440 16, 660 48 C840 74, 980 28, 1108 54" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 48 C240 20, 410 74, 560 56 C710 38, 890 16, 1108 52" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 42 C280 22, 520 68, 760 36 C910 18, 1020 50, 1108 34" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
	}
)

func defaultCalendarLayoutID(t time.Time) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(t.Format("2006-01-02")))
	return int(h.Sum32() % calendarLayoutCount)
}

func defaultCalendarStyleID(t time.Time, count int) int {
	if count <= 1 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(t.Format("2006-01-02") + ":style"))
	return int(h.Sum32() % uint32(count))
}

func (a *App) activeCalendarLayoutID(now time.Time) int {
	today := now.Format("2006-01-02")
	if a.calendarLayoutDate == today && a.calendarLayoutID >= 0 && a.calendarLayoutID < calendarLayoutCount {
		return a.calendarLayoutID
	}
	return defaultCalendarLayoutID(now)
}

func (a *App) activeCalendarStyleID(now time.Time) int {
	count := calendarStyleCount()
	if count <= 1 {
		return 0
	}
	today := now.Format("2006-01-02")
	if a.calendarLayoutDate == today && a.calendarStyleID >= 0 {
		return a.calendarStyleID % count
	}
	return defaultCalendarStyleID(now, count)
}

func (a *App) cycleCalendarLayout(now time.Time) {
	nextLayout := (a.activeCalendarLayoutID(now) + 1) % calendarLayoutCount
	nextStyle := 0
	if count := calendarStyleCount(); count > 1 {
		nextStyle = (a.activeCalendarStyleID(now) + 1) % count
	}
	a.calendarLayoutDate = now.Format("2006-01-02")
	a.calendarLayoutID = nextLayout
	a.calendarStyleID = nextStyle
	a.scheduleLayoutPrefsSave()
}

func calendarEnglishMonthName(m time.Month) string {
	idx := int(m) - 1
	if idx < 0 || idx >= len(calendarMonthNames) {
		return "JANUARY"
	}
	return calendarMonthNames[idx]
}

func (a *App) calendarWeekdayText(t time.Time) string {
	return a.t(fmt.Sprintf("dashboard.weekday%d", int(t.Weekday())))
}

func calendarLunarLine(t time.Time) string {
	lunar := formatChineseLunarDate(t)
	term := chineseSolarTerm(t)
	switch {
	case lunar != "" && term != "":
		return lunar + " · " + term
	case lunar != "":
		return lunar
	default:
		return term
	}
}

// viewDashboardCalendar renders the borderless, fluid Writing Desk daily
// calendar stage with 16 hidden style×position combinations behind a single
// quiet shuffle button, while preserving the original draggable medal badges
// and heatmap utility rail.
func (a *App) viewDashboardCalendar(c *ui.Context, containerW float32) {
	now := time.Now()
	entry := calendarEntryFor(now)
	artBmp := calendarArtworkForStyle(now, a.activeCalendarStyleID(now))
	layoutID := a.activeCalendarLayoutID(now)
	style := layoutID / 4 // 0=OpenDesk, 1=FreeformScatter, 2=WatercolorBackdrop, 3=EssayMasthead
	pos := layoutID % 4

	counts := make(map[string]int, len(a.activity))
	for _, item := range a.activity {
		counts[item.Date] = item.Articles + item.Drafts
	}

	// Subtle vertical parallax on scroll (honoring ReduceMotion).
	parallaxY := float32(0)
	parallaxOpacity := float32(1)
	if !c.Preferences().ReduceMotion {
		parallaxY = a.dashboardScroll.Y * 0.22
		if parallaxY < 0 {
			parallaxY = 0
		} else if parallaxY > 14 {
			parallaxY = 14
		}
		parallaxOpacity = 1 - a.dashboardScroll.Y/360
		if parallaxOpacity < 0.78 {
			parallaxOpacity = 0.78
		} else if parallaxOpacity > 1 {
			parallaxOpacity = 1
		}
	}

	stage := ui.Column(c.Key("dash-masthead")).AlignSelf(ui.Stretch).
		Translate(0, parallaxY).Opacity(parallaxOpacity)
	stageHovered := stage.Hovered()
	stage.Children(func() {
		if containerW < 760 {
			a.viewCalendarCompactStack(c, now, entry, artBmp, counts, containerW, stageHovered)
			return
		}
		switch style {
		case 1:
			a.viewCalendarStyleScatter(c, now, entry, artBmp, counts, containerW, pos, stageHovered)
		case 2:
			a.viewCalendarStyleBackdrop(c, now, entry, artBmp, counts, containerW, pos, stageHovered)
		case 3:
			a.viewCalendarStyleEssay(c, now, entry, artBmp, counts, containerW, pos, stageHovered)
		default:
			a.viewCalendarStyleOpenDesk(c, now, entry, artBmp, counts, containerW, pos, stageHovered)
		}
	})
}

func (a *App) viewCalendarShuffleButton(c *ui.Context, now time.Time, parentHovered bool) {
	pal := a.pal
	btn := ui.ButtonBase(c.Key("dash-cal-shuffle")).
		Label(a.t("dashboard.calendar.shuffle")).
		Size(24, 24).Radius(6).Center().Cursor(ui.CursorPointer).
		Tooltip(a.t("dashboard.calendar.shuffleTooltip")).
		Transition(motionMicroTransition)
	active := btn.Hovered() || btn.FocusVisible()
	if btn.Pressed() {
		btn.Background(pal.active)
	} else if active {
		btn.Background(pal.hover)
	}
	fg := pal.prefsMuted.Alpha(0.48)
	if parentHovered || active {
		fg = pal.prefsInk
	}
	btn.Children(func() {
		ui.Icon(c, lucide.Shuffle()).Size(12.5, 12.5).TextColor(fg)
	})
	if btn.Clicked() {
		a.cycleCalendarLayout(now)
	}
}

func (a *App) viewCalendarDateBlock(c *ui.Context, now time.Time, alignEnd bool, daySize float32) {
	pal := a.pal
	align := ui.Start
	if alignEnd {
		align = ui.End
	}
	monthText := calendarEnglishMonthName(now.Month())
	dayText := fmt.Sprintf("%d", now.Day())
	weekdayText := a.calendarWeekdayText(now)
	lunarText := calendarLunarLine(now)

	ui.Column(c).AlignItems(align).Gap(1).Shrink(0).Children(func() {
		ui.Text(c, monthText).
			Font(calendarDisplayFont).FontSize(13).FontWeight(500).LetterSpacing(0.16).
			TextColor(pal.prefsInk).NoWrap()
		ui.Text(c, dayText).
			Font(calendarDisplayFont).FontSize(daySize).FontWeight(400).
			LineHeight(0.92).FontFeatures("lnum").LetterSpacing(-0.04).
			TextColor(pal.prefsInk).NoWrap()
		ui.Box(c).Height(2)
		ui.Box(c).Width(74).Height(1.5).Background(pal.prefsInk)
		ui.Box(c).Height(5)
		ui.Text(c, weekdayText).
			Font(macPlanetFont).FontSize(12.5).FontWeight(600).LetterSpacing(0.05).
			TextColor(pal.prefsInk).NoWrap()
		if lunarText != "" {
			ui.Text(c, lunarText).
				Font(macPlanetFont).FontSize(11).LetterSpacing(0.03).
				TextColor(pal.prefsMuted).NoWrap()
		}
	})
}

func (a *App) viewCalendarAlmanacVertical(c *ui.Context, almanac string, fontSize float32) {
	if almanac == "" {
		return
	}
	pal := a.pal
	ui.Column(c).AlignItems(ui.Center).Gap(2).Shrink(0).Padding(6, 2, 0, 2).Children(func() {
		for _, r := range []rune(almanac) {
			ui.Text(c, string(r)).
				Font(calendarBrushCNFont).FontSize(fontSize).FontWeight(600).
				TextColor(pal.prefsInk).NoWrap()
		}
	})
}

func (a *App) viewCalendarQuoteBlock(c *ui.Context, entry calendarDayEntry, maxW float32, quoteSize float32, showHorizontalAlmanac bool) {
	pal := a.pal
	citation := entry.Source
	if entry.Creator != "" {
		if citation != "" {
			citation += " · " + entry.Creator
		} else {
			citation = entry.Creator
		}
	}
	col := ui.Column(c).Gap(9).MinWidth(0)
	if maxW > 0 {
		col.MaxWidth(maxW)
	}
	col.Children(func() {
		if showHorizontalAlmanac && entry.Almanac != "" {
			ui.Row(c).AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
				ui.Text(c, entry.Almanac).
					Font(calendarBrushCNFont).FontSize(20).FontWeight(600).LetterSpacing(0.14).
					TextColor(pal.prefsInk).NoWrap()
				if citation != "" {
					ui.Text(c, citation).
						Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted).NoWrap().Ellipsis("…")
				}
			})
		} else if citation != "" {
			ui.Text(c, citation).
				Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted).NoWrap().Ellipsis("…")
		}
		if entry.Quote != "" {
			ui.Text(c, entry.Quote).
				Font(calendarSerifCNFont).FontSize(quoteSize).LineHeight(1.82).
				TextColor(pal.prefsInk.Alpha(0.84)).MaxLines(4).Ellipsis("…")
		}
	})
}

func (a *App) viewCalendarArt(c *ui.Context, bmp *ui.Bitmap, w, h float32, opacity float32) {
	if bmp == nil {
		return
	}
	ui.Box(c).Size(w, h).Center().Shrink(0).Children(func() {
		img := ui.Image(c, bmp).Size(w, h).Fit(ui.Contain)
		if opacity < 1 {
			img.Opacity(opacity)
		}
	})
}

func (a *App) viewCalendarStatsRow(c *ui.Context, now time.Time, counts map[string]int, availW float32, stageHovered bool, reverse bool) {
	const rightRailW = float32(276) // utility rail (with shuffle) + 164px heatmap + gaps
	availBadgeW := availW - rightRailW
	if availBadgeW < 220 {
		availBadgeW = 220
	}

	ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(14).Children(func() {
		if !reverse {
			badgesVisible := a.viewDashboardBadgeTray(c, availBadgeW)
			ui.Row(c).AlignItems(ui.Center).Gap(12).Shrink(0).Children(func() {
				a.viewMastheadUtilityRail(c, badgesVisible)
				a.viewMiniHeatmap(c, counts)
			})
		} else {
			ui.Row(c).AlignItems(ui.Center).Gap(12).Shrink(0).Children(func() {
				a.viewMiniHeatmap(c, counts)
				a.viewMastheadUtilityRail(c, !a.badgesHidden)
			})
			a.viewDashboardBadgeTray(c, availBadgeW)
		}
	})
}

// Style 0 (IDs 0..3): 无框桌案 — Open borderless desk where full-height artwork
// shares the canvas directly beside both the quote/date and the badges/heatmap,
// woven together by a delicate hand-drawn horizon ink curve.
func (a *App) viewCalendarStyleOpenDesk(c *ui.Context, now time.Time, entry calendarDayEntry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered bool) {
	curve := svgCalendarCurveLight[pos]
	if a.pal.dark {
		curve = svgCalendarCurveDark[pos]
	}

	ui.Box(c).AlignSelf(ui.Stretch).Children(func() {
		// Delicate organic horizon curve drifting in the breathing space between editorial & stats.
		ui.Box(c).Absolute().Left(0).Right(0).Bottom(56).Height(68).ZIndex(0).Center().Children(func() {
			ui.Icon(c, curve).Size(min(containerW, float32(1120)), 68)
		})

		ui.Box(c).AlignSelf(ui.Stretch).ZIndex(1).Children(func() {
			switch pos {
			case 1: // 左字右画 — Right tall watercolor spanning both editorial & stats rows
				leftW := containerW - 310 - 28
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(28).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(18).Children(func() {
						ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(24).Children(func() {
							ui.Row(c).AlignItems(ui.Start).Gap(18).Shrink(0).Children(func() {
								a.viewCalendarDateBlock(c, now, false, 84)
								a.viewCalendarAlmanacVertical(c, entry.Almanac, 22)
							})
							ui.Box(c).Grow(1).MinWidth(0).Padding(24, 0, 0, 0).Children(func() {
								a.viewCalendarQuoteBlock(c, entry, 420, 16, false)
							})
						})
						a.viewCalendarStatsRow(c, now, counts, leftW, stageHovered, false)
					})
					ui.Box(c).AlignSelf(ui.Center).Shrink(0).Children(func() {
						a.viewCalendarArt(c, bmp, 310, 326, 1)
					})
				})
			case 2: // 居中水彩 · 四隅散落
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(22).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(20).Children(func() {
						ui.Box(c).Padding(18, 0, 0, 0).Children(func() {
							a.viewCalendarQuoteBlock(c, entry, 330, 15.5, false)
						})
						a.viewDashboardBadgeTray(c, max((containerW-300)/2-14, 240))
					})
					ui.Box(c).AlignSelf(ui.Center).Shrink(0).Children(func() {
						a.viewCalendarArt(c, bmp, 300, 316, 1)
					})
					ui.Column(c).Grow(1).MinWidth(0).AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(20).Children(func() {
						ui.Row(c).AlignItems(ui.Start).Gap(18).Shrink(0).Children(func() {
							a.viewCalendarAlmanacVertical(c, entry.Almanac, 22)
							a.viewCalendarDateBlock(c, now, true, 82)
						})
						ui.Row(c).AlignItems(ui.Center).Gap(12).Shrink(0).Children(func() {
							a.viewMastheadUtilityRail(c, !a.badgesHidden)
							a.viewMiniHeatmap(c, counts)
						})
					})
				})
			case 3: // 散文首行舒展 · 大图居中压底
				ui.Column(c).AlignSelf(ui.Stretch).Gap(6).Children(func() {
					ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(24).Children(func() {
						ui.Box(c).Grow(1).MinWidth(0).Padding(8, 0, 0, 0).Children(func() {
							a.viewCalendarQuoteBlock(c, entry, 540, 16.5, true)
						})
						a.viewCalendarDateBlock(c, now, true, 84)
					})
					ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(18).Children(func() {
						badgesVisible := a.viewDashboardBadgeTray(c, max(containerW-540, 240))
						a.viewCalendarArt(c, bmp, 236, 244, 1)
						ui.Row(c).AlignItems(ui.Center).Gap(12).Shrink(0).Children(func() {
							a.viewMastheadUtilityRail(c, badgesVisible)
							a.viewMiniHeatmap(c, counts)
						})
					})
				})
			default: // pos 0: 左画右字（左高画幅贯穿上下，右上引言与大日期，右下徽章与热力图）
				rightW := containerW - 310 - 28
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(28).Children(func() {
					ui.Box(c).AlignSelf(ui.Center).Shrink(0).Children(func() {
						a.viewCalendarArt(c, bmp, 310, 326, 1)
					})
					ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(18).Children(func() {
						ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(24).Children(func() {
							ui.Box(c).Grow(1).MinWidth(0).Padding(22, 0, 0, 0).Children(func() {
								a.viewCalendarQuoteBlock(c, entry, 420, 16, false)
							})
							ui.Row(c).AlignItems(ui.Start).Gap(18).Shrink(0).Children(func() {
								a.viewCalendarAlmanacVertical(c, entry.Almanac, 22)
								a.viewCalendarDateBlock(c, now, true, 84)
							})
						})
						a.viewCalendarStatsRow(c, now, counts, rightW, stageHovered, false)
					})
				})
			}
		})
	})
}

// Style 1 (IDs 4..7): 自由散落 — Asymmetric studio-desk rhythm with staggered vertical offsets.
func (a *App) viewCalendarStyleScatter(c *ui.Context, now time.Time, entry calendarDayEntry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered bool) {
	switch pos {
	case 1: // 左上大日期 · 中下引言 · 右上大水彩 · 左下热力图与徽章
		leftW := containerW - 300 - 26
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(26).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(18).Children(func() {
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(20).Children(func() {
					ui.Row(c).AlignItems(ui.Start).Gap(16).Shrink(0).Children(func() {
						a.viewCalendarDateBlock(c, now, false, 86)
						ui.Box(c).Padding(20, 0, 0, 0).Children(func() {
							a.viewCalendarAlmanacVertical(c, entry.Almanac, 22)
						})
					})
					ui.Box(c).Grow(1).MinWidth(0).Padding(42, 0, 0, 0).Children(func() {
						a.viewCalendarQuoteBlock(c, entry, 390, 15.5, false)
					})
				})
				a.viewCalendarStatsRow(c, now, counts, leftW, stageHovered, true)
			})
			ui.Box(c).AlignSelf(ui.Center).Shrink(0).Children(func() {
				a.viewCalendarArt(c, bmp, 300, 316, 1)
			})
		})
	case 2: // 左下沉引言 · 中央大水彩 · 右上日期
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(22).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(20).Children(func() {
				ui.Box(c).Padding(36, 0, 0, 0).Children(func() {
					a.viewCalendarQuoteBlock(c, entry, 320, 15.5, false)
				})
				a.viewDashboardBadgeTray(c, max((containerW-306)/2-14, 240))
			})
			ui.Box(c).AlignSelf(ui.Center).Shrink(0).Children(func() {
				a.viewCalendarArt(c, bmp, 306, 322, 1)
			})
			ui.Column(c).Grow(1).MinWidth(0).AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(20).Children(func() {
				ui.Row(c).AlignItems(ui.Start).Gap(16).Shrink(0).Children(func() {
					ui.Box(c).Padding(16, 0, 0, 0).Children(func() {
						a.viewCalendarAlmanacVertical(c, entry.Almanac, 22)
					})
					a.viewCalendarDateBlock(c, now, true, 84)
				})
				ui.Row(c).AlignItems(ui.Center).Gap(10).Shrink(0).Children(func() {
					a.viewCalendarShuffleButton(c, now, stageHovered)
					a.viewMastheadUtilityRail(c, !a.badgesHidden)
					a.viewMiniHeatmap(c, counts)
				})
			})
		})
	case 3: // 顶部引言 + 左下热力图 + 右侧大水彩与日期
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(26).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(18).Children(func() {
				a.viewCalendarQuoteBlock(c, entry, 520, 16, true)
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
					badgesVisible := a.viewDashboardBadgeTray(c, max(containerW-560, 240))
					ui.Row(c).AlignItems(ui.Center).Gap(10).Shrink(0).Children(func() {
						a.viewCalendarShuffleButton(c, now, stageHovered)
						a.viewMastheadUtilityRail(c, badgesVisible)
						a.viewMiniHeatmap(c, counts)
					})
				})
			})
			ui.Column(c).AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(8).Shrink(0).Children(func() {
				a.viewCalendarDateBlock(c, now, true, 78)
				a.viewCalendarArt(c, bmp, 210, 220, 1)
			})
		})
	default: // pos 0: 左上大水彩 · 中下沉引言 · 右上大日期 · 右下徽章热力图
		rightW := containerW - 304 - 26
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Gap(26).Children(func() {
			ui.Box(c).AlignSelf(ui.Center).Shrink(0).Children(func() {
				a.viewCalendarArt(c, bmp, 304, 320, 1)
			})
			ui.Column(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).Gap(18).Children(func() {
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(20).Children(func() {
					ui.Box(c).Grow(1).MinWidth(0).Padding(34, 0, 0, 0).Children(func() {
						a.viewCalendarQuoteBlock(c, entry, 400, 15.5, false)
					})
					ui.Row(c).AlignItems(ui.Start).Gap(16).Shrink(0).Children(func() {
						ui.Box(c).Padding(16, 0, 0, 0).Children(func() {
							a.viewCalendarAlmanacVertical(c, entry.Almanac, 22)
						})
						a.viewCalendarDateBlock(c, now, true, 86)
					})
				})
				a.viewCalendarStatsRow(c, now, counts, rightW, stageHovered, false)
			})
		})
	}
}

// Style 2 (IDs 8..11): 水彩衬底手账 — Translucent watercolor wash drifting behind crisp foreground typography.
func (a *App) viewCalendarStyleBackdrop(c *ui.Context, now time.Time, entry calendarDayEntry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered bool) {
	artOpacity := float32(0.46)
	if a.pal.dark {
		artOpacity = 0.36
	}

	ui.Box(c).AlignSelf(ui.Stretch).MinHeight(318).Children(func() {
		if bmp != nil {
			bg := ui.Box(c).Absolute().Size(380, 390).ZIndex(0)
			switch pos {
			case 1:
				bg.Top(-26).Left(110)
			case 2:
				bg.Top(-24).Left(max((containerW-380)/2, 40))
			case 3:
				bg.Top(-12).Right(230)
			default:
				bg.Top(-26).Right(210)
			}
			bg.Children(func() {
				ui.Image(c, bmp).Size(380, 390).Fit(ui.Contain).Opacity(artOpacity)
			})
		}

		ui.Column(c).AlignSelf(ui.Stretch).MinHeight(318).Justify(ui.SpaceBetween).Gap(22).Padding(10, 6, 4, 6).ZIndex(1).Children(func() {
			reversed := pos == 1 || pos == 3
			ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(28).Children(func() {
				if !reversed {
					ui.Box(c).Padding(10, 0, 0, 0).Grow(1).MinWidth(0).Children(func() {
						a.viewCalendarQuoteBlock(c, entry, 520, 16.5, true)
					})
					a.viewCalendarDateBlock(c, now, true, 88)
				} else {
					a.viewCalendarDateBlock(c, now, false, 88)
					ui.Box(c).Padding(10, 0, 0, 0).Grow(1).MinWidth(0).Children(func() {
						a.viewCalendarQuoteBlock(c, entry, 520, 16.5, true)
					})
				}
			})
			a.viewCalendarStatsRow(c, now, counts, containerW, stageHovered, false)
		})
	})
}

// Style 3 (IDs 12..15): 随笔留白抬头 — Whisper-quiet compact essay masthead.
func (a *App) viewCalendarStyleEssay(c *ui.Context, now time.Time, entry calendarDayEntry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered bool) {
	flipOuter := pos == 1 || pos == 3
	flipInner := pos == 2 || pos == 3

	renderDateMini := func() {
		ui.Row(c).AlignItems(ui.End).Gap(12).Shrink(0).Children(func() {
			ui.Text(c, fmt.Sprintf("%d", now.Day())).
				Font(calendarDisplayFont).FontSize(76).FontWeight(400).
				LineHeight(0.88).FontFeatures("lnum").LetterSpacing(-0.04).
				TextColor(a.pal.prefsInk).NoWrap()
			ui.Column(c).Gap(2).Padding(0, 0, 6, 0).Children(func() {
				ui.Text(c, calendarEnglishMonthName(now.Month())).
					Font(calendarDisplayFont).FontSize(12).LetterSpacing(0.14).
					TextColor(a.pal.prefsInk).NoWrap()
				ui.Text(c, a.calendarWeekdayText(now)).
					Font(macPlanetFont).FontSize(12).FontWeight(600).
					TextColor(a.pal.prefsInk).NoWrap()
				if lunar := calendarLunarLine(now); lunar != "" {
					ui.Text(c, lunar).
						Font(macPlanetFont).FontSize(11).
						TextColor(a.pal.prefsMuted).NoWrap()
				}
			})
		})
	}

	renderLeftCluster := func() {
		ui.Row(c).AlignItems(ui.Center).Gap(20).Grow(1).MinWidth(0).Children(func() {
			if !flipInner {
				renderDateMini()
				a.viewCalendarArt(c, bmp, 164, 172, 1)
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					a.viewCalendarQuoteBlock(c, entry, 330, 14.5, true)
				})
			} else {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					a.viewCalendarQuoteBlock(c, entry, 330, 14.5, true)
				})
				a.viewCalendarArt(c, bmp, 164, 172, 1)
				renderDateMini()
			}
		})
	}

	ui.Column(c).AlignSelf(ui.Stretch).Gap(10).Children(func() {
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(18).Children(func() {
			if !flipOuter {
				renderLeftCluster()
				ui.Row(c).AlignItems(ui.Center).Gap(12).Shrink(0).Children(func() {
					a.viewMastheadUtilityRail(c, !a.badgesHidden)
					a.viewMiniHeatmap(c, counts)
				})
			} else {
				ui.Row(c).AlignItems(ui.Center).Gap(12).Shrink(0).Children(func() {
					a.viewMiniHeatmap(c, counts)
					a.viewMastheadUtilityRail(c, !a.badgesHidden)
				})
				renderLeftCluster()
			}
		})
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Children(func() {
			a.viewDashboardBadgeTray(c, min(containerW, float32(520)))
		})
	})
}

// Compact vertical fallback for narrow window widths (< 760px).
func (a *App) viewCalendarCompactStack(c *ui.Context, now time.Time, entry calendarDayEntry, bmp *ui.Bitmap, counts map[string]int, containerW float32, stageHovered bool) {
	ui.Column(c).AlignSelf(ui.Stretch).Gap(14).Children(func() {
		ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
			a.viewCalendarArt(c, bmp, 140, 148, 1)
			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				a.viewCalendarQuoteBlock(c, entry, 320, 14, true)
			})
			a.viewCalendarDateBlock(c, now, true, 64)
		})
		a.viewCalendarStatsRow(c, now, counts, containerW, stageHovered, false)
	})
}
