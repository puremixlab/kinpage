package nativeui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/store"
)

const (
	readerOutlineWidth float32 = 244
	readerMonoFont             = "Consolas"
)

var (
	readerArticleTransition = ui.ElementTransition{
		Duration: motionEnterDuration,
		Ease:     motionEaseOut,
		Position: true,
	}
	readerOutlineCardTransition = ui.ElementTransition{
		Duration:     motionOverlayDuration,
		ExitDuration: motionMicroDuration,
		Ease:         motionEaseOut,
		Enter:        &ui.Motion{Opacity: 0, X: 14},
		Exit:         &ui.Motion{Opacity: 0, X: 10},
	}
)

type readerHeading struct {
	Level      int
	Title      string
	Line       int
	TotalLines int
}

type readerSection struct {
	HeadingIndex int // -1 for intro content before the first heading
	Content      string
}

var (
	mdLinkPattern   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdInlineMarkers = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "")
)

func cleanHeadingTitle(raw string) string {
	s := strings.TrimSpace(raw)
	// Strip optional trailing ATX closing hashes (e.g. "## Title ##").
	s = strings.TrimRight(s, " \t")
	if strings.HasSuffix(s, "#") {
		trimmed := strings.TrimRight(s, "#")
		if trimmed == "" || strings.HasSuffix(trimmed, " ") || strings.HasSuffix(trimmed, "\t") {
			s = strings.TrimSpace(trimmed)
		}
	}
	s = mdLinkPattern.ReplaceAllString(s, "$1")
	s = mdInlineMarkers.Replace(s)
	return strings.TrimSpace(s)
}

func parseATXHeading(line string) (level int, title string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return 0, "", false
	}
	n := 0
	for n < len(trimmed) && n < 6 && trimmed[n] == '#' {
		n++
	}
	if n == 0 || n >= len(trimmed) || (trimmed[n] != ' ' && trimmed[n] != '\t') {
		return 0, "", false
	}
	title = cleanHeadingTitle(trimmed[n+1:])
	if title == "" {
		return 0, "", false
	}
	return n, title, true
}

// extractMarkdownOutline parses ATX headings (#..######) outside fenced code
// blocks and splits the markdown into heading-anchored sections so each heading
// can be measured and jumped to inside the native reader scroll container.
func extractMarkdownOutline(md string) ([]readerHeading, []readerSection) {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	totalLines := len(lines)
	if totalLines == 0 {
		return nil, nil
	}

	var headings []readerHeading
	var sections []readerSection
	var curBuf []string
	curHeadingIdx := -1

	inFence := false
	var fenceChar byte
	fenceLen := 0

	flush := func() {
		if len(curBuf) == 0 {
			return
		}
		sections = append(sections, readerSection{
			HeadingIndex: curHeadingIdx,
			Content:      strings.Join(curBuf, "\n"),
		})
		curBuf = nil
	}

	for i, line := range lines {
		trimLeft := strings.TrimLeft(line, " ")
		if !inFence {
			if len(line)-len(trimLeft) <= 3 && len(trimLeft) >= 3 && (trimLeft[0] == '`' || trimLeft[0] == '~') {
				ch := trimLeft[0]
				cnt := 0
				for cnt < len(trimLeft) && trimLeft[cnt] == ch {
					cnt++
				}
				if cnt >= 3 {
					inFence = true
					fenceChar = ch
					fenceLen = cnt
					curBuf = append(curBuf, line)
					continue
				}
			}
			if level, title, ok := parseATXHeading(line); ok {
				flush()
				curHeadingIdx = len(headings)
				headings = append(headings, readerHeading{
					Level:      level,
					Title:      title,
					Line:       i,
					TotalLines: totalLines,
				})
				curBuf = append(curBuf, line)
				continue
			}
		} else {
			if len(line)-len(trimLeft) <= 3 && len(trimLeft) >= fenceLen && trimLeft[0] == fenceChar {
				cnt := 0
				for cnt < len(trimLeft) && trimLeft[cnt] == fenceChar {
					cnt++
				}
				if cnt >= fenceLen && strings.TrimSpace(trimLeft[cnt:]) == "" {
					inFence = false
				}
			}
		}
		curBuf = append(curBuf, line)
	}
	flush()
	return headings, sections
}

// estimateReadingMinutes returns the estimated reading time in minutes (min 1)
// for mixed CJK and Latin Markdown content.
func estimateReadingMinutes(md string) int {
	cjk := 0
	latinWords := 0
	inWord := false
	for _, r := range md {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			cjk++
			inWord = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				latinWords++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	mins := float64(cjk)/350.0 + float64(latinWords)/220.0
	if mins < 1 {
		return 1
	}
	return int(math.Ceil(mins))
}

func (a *App) readerHeadingTargetY(idx int, headings []readerHeading) float32 {
	if idx >= 0 && idx < len(a.readerHeadingOffsets) && a.readerHeadingOffsets[idx] >= 0 {
		return a.readerHeadingOffsets[idx]
	}
	if idx >= 0 && idx < len(headings) && headings[idx].TotalLines > 0 && a.readerScroll.MaxY > 0 {
		ratio := float32(headings[idx].Line) / float32(headings[idx].TotalLines)
		return ratio * a.readerScroll.MaxY
	}
	return 0
}

// activeOutlineHeadingIndex returns the heading index currently in view based
// on readerScroll.Y and measured heading Y offsets (with line-ratio fallback).
func (a *App) activeOutlineHeadingIndex(headings []readerHeading) int {
	if len(headings) == 0 {
		return -1
	}
	if a.readerScroll.MaxY > 0 && a.readerScroll.Y >= a.readerScroll.MaxY-8 {
		return len(headings) - 1
	}
	const lead float32 = 56
	active := 0
	for i := range headings {
		y := a.readerHeadingTargetY(i, headings)
		if y <= a.readerScroll.Y+lead {
			active = i
		} else {
			break
		}
	}
	return active
}

func (a *App) readerProgressFraction(content string) float32 {
	if a.readerScroll.MaxY > 0 {
		p := a.readerScroll.Y / a.readerScroll.MaxY
		if p < 0 {
			return 0
		}
		if p > 1 {
			return 1
		}
		return p
	}
	if strings.TrimSpace(content) != "" {
		return 1
	}
	return 0
}

func (a *App) viewReaderSideButtons(c *ui.Context, pal macPalette) {
	ui.Row(c.Key("reader-side-actions")).Gap(6).AlignItems(ui.Center).
		Padding(3, 5, 3, 5).Radius(8).Background(pal.canvas.Alpha(0.92)).Children(func() {
		// 1. More (更多) — visual placeholder for now.
		_ = toolbarIconBtnColored(c, "reader-side-more", lucide.Ellipsis(), pal.secondary, a.t("reader.side.more"), pal)

		// 2. Outline / Summary (摘要) — toggles the TOC + reading progress panel.
		outlineBtn := ui.ButtonBase(c.Key("reader-side-outline")).
			Label(a.t("reader.side.outline")).Size(28, 28).Radius(6).
			Center().Cursor(ui.CursorPointer).Tooltip(a.t("reader.side.outline")).
			Transition(rowHoverTransition)
		iconColor := pal.secondary
		if a.readerOutlineOpen {
			outlineBtn.Background(pal.hover)
			iconColor = pal.ink
		}
		if outlineBtn.Pressed() {
			outlineBtn.Background(pal.active)
		} else if outlineBtn.Hovered() {
			outlineBtn.Background(pal.hover)
			iconColor = pal.ink
		}
		outlineBtn.Children(func() {
			ui.Icon(c, lucide.List()).Size(15, 15).TextColor(iconColor)
		})
		if outlineBtn.Clicked() {
			a.readerOutlineOpen = !a.readerOutlineOpen
		}

		// 3. Show Tabs (显示标签页) — visual placeholder for now.
		_ = toolbarIconBtnColored(c, "reader-side-tabs", lucide.PanelRight(), pal.secondary, a.t("reader.side.tabs"), pal)
	})
}

func (a *App) viewReaderOutlinePanel(c *ui.Context, art *store.Article, headings []readerHeading, pal macPalette) {
	activeIdx := a.activeOutlineHeadingIndex(headings)
	progress := a.readerProgressFraction(art.Content)
	pct := int(math.Round(float64(progress * 100)))
	readMins := estimateReadingMinutes(art.Content)

	minLevel := 6
	for _, h := range headings {
		if h.Level < minLevel {
			minLevel = h.Level
		}
	}
	if minLevel > 6 {
		minLevel = 1
	}

	panelBg := pal.prefsCard
	if !pal.dark {
		panelBg = ui.Hex("#ffffff").Alpha(0.96)
	} else {
		panelBg = pal.prefsCard.Alpha(0.96)
	}

	ui.Column(c.Key("reader-outline-panel")).
		Width(244).Radius(10).Background(panelBg).
		Border(0.5, pal.prefsCardBorder).
		Shadow(0, 4, 16, 0, pal.prefsCardShadow).
		Padding(16, 16, 16, 16).Gap(12).Children(func() {
		// Article title at top of outline (editorial style).
		ui.Text(c, a.fallbackTitle(art.Title)).
			Font(macPlanetFont).FontSize(13.5).FontWeight(600).LineHeight(1.35).
			TextColor(pal.ink).MaxLines(2).Ellipsis("…")

		// Section header ("TREE" / "目录").
		ui.Text(c, a.t("reader.outline.tree")).
			Font(macPlanetFont).FontSize(10.5).FontWeight(600).LetterSpacing(0.08).
			TextColor(pal.muted)

		// Heading tree (natural height, scrolls only when exceeding max height).
		ui.Scroll(c.Key("reader-outline-scroll")).TrackScroll(&a.readerOutlineScroll).
			MaxHeight(340).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(3).AlignSelf(ui.Stretch).Children(func() {
				if len(headings) == 0 {
					ui.Text(c, a.t("reader.outline.empty")).
						Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
					return
				}
				for i, h := range headings {
					idx := i
					item := h
					isActive := idx == activeIdx
					indent := float32(item.Level-minLevel) * 12
					if indent < 0 {
						indent = 0
					}
					if indent > 36 {
						indent = 36
					}

					row := ui.ButtonBase(c.Key(fmt.Sprintf("reader-toc-%d", idx))).
						Label(a.tf("reader.outline.jumpTo", item.Title)).AlignSelf(ui.Stretch).
						Justify(ui.Start).AlignItems(ui.Center).
						Padding(4, 6, 4, 4+indent).Radius(5).
						Cursor(ui.CursorPointer).Tooltip(item.Title).
						Transition(rowHoverTransition)
					if row.Pressed() {
						row.Background(pal.active)
					} else if row.Hovered() {
						row.Background(pal.hover)
					}
					row.Children(func() {
						ui.Row(c).Gap(5).AlignItems(ui.Center).AlignSelf(ui.Stretch).Children(func() {
							branchCol := pal.muted.Alpha(0.55)
							textCol := pal.muted
							weight := 400
							if isActive {
								branchCol = pal.ink
								textCol = pal.ink
								weight = 600
							}
							ui.Text(c, "└").Font(readerMonoFont).FontSize(11).TextColor(branchCol).NoWrap()
							ui.Text(c, item.Title).
								Font(macPlanetFont).FontSize(12.5).FontWeight(weight).
								TextColor(textCol).MaxLines(1).Ellipsis("…").Grow(1).MinWidth(0)
						})
					})
					if row.Clicked() {
						targetY := a.readerHeadingTargetY(idx, headings) - 16
						if targetY < 0 {
							targetY = 0
						}
						if c.Preferences().ReduceMotion {
							a.readerScroll.Y = targetY
						} else {
							a.readerScroll.ScrollTo(0, targetY, ui.Animation{Duration: motionEnterDuration, Ease: motionEaseOut})
						}
					}
				}
			})
		})

		// Reading progress bar + percentage + estimated read time directly below the directory.
		ui.Column(c).Gap(8).Padding(4, 0, 0, 0).AlignSelf(ui.Stretch).Shrink(0).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(10).AlignSelf(ui.Stretch).Children(func() {
				trackColor := pal.line
				fillColor := pal.ink
				ui.Box(c.Key("reader-outline-progress")).Grow(1).Height(12).Draw(func(p *ui.Painter, bounds ui.Rect) {
					barY := bounds.Y + 2
					barH := bounds.H - 4
					// Subtle hatched track background.
					p.Fill(ui.Rect{X: bounds.X, Y: barY, W: bounds.W, H: barH}, trackColor.Alpha(0.35), 2)
					hatchCol := pal.muted.Alpha(0.28)
					for x := bounds.X + 4; x < bounds.X+bounds.W-2; x += 6 {
						var line ui.Path
						line.MoveTo(x, barY+barH)
						line.LineTo(x+3, barY)
						p.StrokePath(&line, 0.75, hatchCol)
					}
					// Filled progress bar + leading marker.
					fillW := bounds.W * progress
					if fillW < 3 {
						fillW = 3
					}
					if fillW > bounds.W {
						fillW = bounds.W
					}
					p.Fill(ui.Rect{X: bounds.X, Y: barY, W: fillW, H: barH}, fillColor, 1.5)
				})
				ui.Text(c, fmt.Sprintf("%02d%%", pct)).
					Font(readerMonoFont).FontSize(11.5).FontWeight(500).
					TextColor(pal.secondary).NoWrap()
			})
			ui.Text(c, a.tf("reader.outline.minRead", readMins)).
				Font(readerMonoFont).FontSize(11).LetterSpacing(0.06).
				TextColor(pal.muted)
		})
	})
}
