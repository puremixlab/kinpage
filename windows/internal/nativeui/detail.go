package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	lobemd "github.com/lobehub/lobe-mygo/pkg/markdown"
	"windows/internal/store"
)

func (a *App) detailColumnWidth(c *ui.Context, maxW float32) float32 {
	winW, _ := c.Size()
	if winW <= 0 {
		return maxW
	}
	used := float32(0)
	if !a.sidebarCollapsed {
		sw := a.sidebarWidth
		if sw < 220 {
			sw = 228
		}
		used += sw
	}
	if !a.postsCollapsed {
		pw := a.postsPanelWidth
		if pw < 240 {
			pw = 280
		}
		used += pw
	}
	rightPad := float32(36)
	if a.readerOutlineOpen && a.mode == viewSite && !a.editing {
		rightPad = readerOutlineWidth + 44 // 244px card + 20px right margin + 20px breathing gap
	}
	avail := winW - used - 36 - rightPad
	if avail < 360 {
		avail = 360
	}
	if avail > maxW {
		return maxW
	}
	return avail
}

func (a *App) viewDetailPane(c *ui.Context) {
	ui.Column(c).Fill().Background(a.pal.canvas).Children(func() {
		a.viewDetailToolbar(c, true)
		ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
			if a.editing {
				a.viewEditor(c)
			} else {
				a.viewArticleReader(c)
			}
		})
	})
}

type readerDocument struct {
	content  string
	headings []readerHeading
	sections []readerSection
	todos    []store.TodoItem
}

func (a *App) parsedReaderDocument(content string) *readerDocument {
	if a.readerDocument == nil || a.readerDocument.content != content {
		headings, sections := extractMarkdownOutline(content)
		a.readerDocument = &readerDocument{content: content, headings: headings, sections: sections, todos: store.ParseMarkdownTodos(content)}
	}
	return a.readerDocument
}

func (a *App) viewArticleReader(c *ui.Context) {
	pal := a.pal
	art := a.currentArticle()
	if art == nil {
		ui.Column(c).Fill().Background(pal.canvas).Center().Children(func() {
			display.Empty(c, display.EmptyProps{
				Icon:        lucide.BookOpen(),
				Title:       a.t("reader.emptyTitle"),
				Description: a.t("reader.emptyDesc"),
				Action: func() {
					if site := a.currentSite(); site != nil {
						if macPrimaryButton(c, "empty-compose", a.t("reader.writeNewPost"), pal) {
							a.startNewDraft(site.ID)
						}
					}
				},
			})
		})
		return
	}

	doc := a.parsedReaderDocument(art.Content)
	headings, sections := doc.headings, doc.sections
	artKey := fmt.Sprintf("%s:%s:%d", art.SiteID, art.ID, art.Modified.UnixNano())
	if a.readerOutlineArtID != artKey || len(a.readerHeadingOffsets) != len(headings) {
		a.readerOutlineArtID = artKey
		a.readerContentTopSet = false
		a.readerHeadingOffsets = make([]float32, len(headings))
		for i := range a.readerHeadingOffsets {
			a.readerHeadingOffsets[i] = -1
		}
	}

	colW := a.detailColumnWidth(c, 740)
	articleAlign := ui.Center
	padRight := float32(36)
	if a.readerOutlineOpen {
		articleAlign = ui.Start
		padRight = readerOutlineWidth + 44
	}
	ui.Box(c).Fill().Background(pal.canvas).Draw(func(_ *ui.Painter, bounds ui.Rect) {
		a.readerContentTopY = bounds.Y
		a.readerContentTopSet = true
	}).Children(func() {
		ui.Scroll(c).TrackScroll(&a.readerScroll).Fill().Background(pal.canvas).Children(func() {
			ui.Column(c).AlignSelf(ui.Stretch).AlignItems(articleAlign).Padding(28, padRight, 28, 36).Children(func() {
				articleCol := ui.Column(c.Key("reader-article-column")).Width(colW).Gap(12)
				if !c.Preferences().ReduceMotion {
					articleCol.Transition(readerArticleTransition)
				}
				articleCol.Children(func() {
					ui.Text(c, a.fallbackTitle(art.Title)).Font(macPlanetFont).FontSize(28).FontWeight(600).LetterSpacing(-0.015).TextColor(pal.ink)
					var meta []string
					if site := a.currentSite(); site != nil {
						meta = append(meta, a.fallbackTitle(site.Name))
					}
					if !art.Modified.IsZero() {
						meta = append(meta, a.formatReaderDate(art.Modified))
					}
					if art.Pinned != nil {
						meta = append(meta, a.t("reader.pinnedBadge"))
					}
					if art.Slug != "" {
						meta = append(meta, "/"+art.Slug)
					}
					if len(art.Tags) > 0 {
						meta = append(meta, a.tf("reader.tagCount", len(art.Tags)))
					}
					if len(meta) > 0 {
						ui.Text(c, strings.Join(meta, "   ·   ")).Font(macPlanetFont).FontSize(12.5).TextColor(pal.muted)
					}
					hairlineH(c, pal)
					if todos := doc.todos; len(todos) > 0 {
						doneCount := 0
						for _, td := range todos {
							if td.Checked {
								doneCount++
							}
						}
						macInsetCard(c, pal, func() {
							ui.Text(c, a.tf("reader.todosHeading", doneCount, len(todos))).
								Font(macPlanetFont).FontSize(12).FontWeight(600).TextColor(pal.muted)
							for _, td := range todos {
								item := td
								checked := item.Checked
								ui.Checkbox(c.Key(fmt.Sprintf("todo-%s-%d", art.ID, item.LineIndex)), &checked, item.Text)
								if checked != item.Checked && a.backend != nil {
									if updated, err := a.backend.ToggleArticleTodo(art.SiteID, art.ID, item.LineIndex); err != nil {
										a.setError(a.tf("status.todoToggleErr", err.Error()))
									} else {
										for i := range a.articles {
											if a.articles[i].ID == updated.ID && a.articles[i].SiteID == updated.SiteID {
												a.articles[i] = updated
												break
											}
										}
										a.reloadDashboard()
									}
								}
							}
						})
					}
					key := fmt.Sprintf("article-markdown-%s-%s-%d", art.SiteID, art.ID, art.Modified.UnixNano())
					mdProps := lobemd.MarkdownProps{
						FontSize:              15,
						LineHeight:            1.8,
						HeaderMultiple:        0.65,
						MarginMultiple:        1.2,
						FullFeaturedCodeBlock: true,
						LoadImage:             a.markdownAttachmentLoader(art.SiteID, art.ID, ""),
					}
					if len(headings) == 0 {
						a.viewMarkdownWithFlowcharts(c, key, art.Content, mdProps, pal)
					} else {
						ui.Column(c).AlignSelf(ui.Stretch).Gap(0).Children(func() {
							for i, sec := range sections {
								if sec.HeadingIndex >= 0 {
									hIdx := sec.HeadingIndex
									ui.Box(c.Key(fmt.Sprintf("reader-heading-anchor-%s-%d", art.ID, hIdx))).Size(1, 0).Draw(func(_ *ui.Painter, bounds ui.Rect) {
										if a.readerContentTopSet && hIdx < len(a.readerHeadingOffsets) {
											a.readerHeadingOffsets[hIdx] = (bounds.Y - a.readerContentTopY) + a.readerScroll.Y
										}
									})
								}
								a.viewMarkdownWithFlowcharts(c, fmt.Sprintf("%s-sec-%d", key, i), sec.Content, mdProps, pal)
							}
						})
					}
				})
			})
		})

		// Top-right 3-button cluster vertically aligned with the 28px article title.
		ui.Box(c).Absolute().Top(29).Right(20).ZIndex(12).Children(func() {
			a.viewReaderSideButtons(c, pal)
		})

		// Floating outline card fixed below the 3-button cluster.
		if a.readerOutlineOpen {
			outlineWrap := ui.Box(c.Key("reader-outline-float")).Absolute().Top(70).Right(20).ZIndex(11)
			if !c.Preferences().ReduceMotion {
				outlineWrap.Transition(readerOutlineCardTransition)
			}
			outlineWrap.Children(func() {
				a.viewReaderOutlinePanel(c, art, headings, pal)
			})
		}
	})
}
