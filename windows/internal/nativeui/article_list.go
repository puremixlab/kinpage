package nativeui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"windows/internal/store"
)

func (a *App) viewSiteWorkspace(c *ui.Context) {
	if a.postsCollapsed {
		a.viewDetailPane(c)
		return
	}
	ui.Split(c.Key("site-split"), &a.postsPanelWidth,
		func() { a.viewPostsPanel(c) },
		func() { a.viewDetailPane(c) },
	).SplitReset(276).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)
}

func (a *App) matchesSiteFilter(art store.Article) bool {
	switch a.listFilter {
	case listFilterPages:
		return art.ArticleType == 1
	case listFilterNav:
		return art.IsIncludedInNavigation
	case listFilterPinned:
		return art.Pinned != nil
	case listFilterStarred:
		if !art.Starred {
			return false
		}
		if a.starTypeFilter >= 0 {
			return art.StarType == a.starTypeFilter
		}
		return true
	default:
		return true
	}
}

func (a *App) viewPostsPanel(c *ui.Context) {
	pal := a.pal
	site := a.currentSite()
	if site == nil {
		return
	}
	siteID := site.ID
	query := strings.ToLower(strings.TrimSpace(a.postSearchQuery))

	var filteredDrafts []store.Draft
	if a.listFilter == listFilterAll {
		for _, d := range a.drafts {
			title := a.fallbackTitle(d.Title)
			if query != "" && !strings.Contains(strings.ToLower(title), query) {
				continue
			}
			filteredDrafts = append(filteredDrafts, d)
		}
	}

	var filteredArticles []store.Article
	for _, art := range a.articles {
		if !a.matchesSiteFilter(art) {
			continue
		}
		title := a.fallbackTitle(art.Title)
		if query != "" && !strings.Contains(strings.ToLower(title), query) {
			continue
		}
		filteredArticles = append(filteredArticles, art)
	}

	totalVisible := len(filteredDrafts) + len(filteredArticles)
	subtitle := a.tf("list.articleCount", totalVisible)
	if a.listFilter != listFilterAll {
		subtitle += a.t("filter.suffix")
	}

	type articleWithState struct {
		art   store.Article
		state articlePublishState
	}
	var pendingArticles, publishedArticles []articleWithState
	for _, art := range filteredArticles {
		st := a.articlePublishStateFor(*site, art)
		if st.published {
			publishedArticles = append(publishedArticles, articleWithState{art: art, state: st})
		} else {
			pendingArticles = append(pendingArticles, articleWithState{art: art, state: st})
		}
	}

	renderArticleItem := func(entry articleWithState) {
		item := entry.art
		artID := item.ID
		title := a.fallbackTitle(item.Title)
		selected := !a.editing && a.selectedReadID == artID
		navWeight := 0
		if item.IsIncludedInNavigation {
			navWeight = item.NavigationWeight
			if navWeight <= 0 {
				navWeight = 1
			}
		}
		row := articleRow(c, articleRowProps{
			key:         "article-" + artID,
			ariaLabel:   title,
			title:       title,
			summary:     excerptText(item.Content, 80),
			dateText:    a.formatRelativeDate(item.Modified),
			selected:    selected,
			starred:     item.Starred,
			starType:    item.StarType,
			pinned:      item.Pinned != nil,
			isPage:      item.ArticleType == 1,
			navWeight:   navWeight,
			attachments: len(item.Attachments),
			statusBadge: entry.state.label,
			statusTone:  entry.state.tone,
			locale:      a.Locale(),
		}, pal).ContextMenu(a.articleContextMenu(item))
		if row.Clicked() {
			a.guardUnsaved(func() { a.openArticleForRead(siteID, artID) })
		}
		if !selected {
			ui.Box(c).Padding(0, 12, 0, 24).AlignSelf(ui.Stretch).Children(func() { hairlineH(c, pal) })
		}
	}

	ui.Column(c).Fill().MinWidth(240).Background(pal.canvas).Children(func() {
		// Full-height Column 2 integrated 44px header (macOS navigationTitle + navigationSubtitle + filter menu).
		a.viewListPaneHeader(c, a.fallbackTitle(site.Name), subtitle, false)

		// Inline list filter bar: hidden by default, toggled via Ctrl+F or filter menu.
		if a.listSearchOpen {
			ui.Row(c).Padding(8, 10, 4, 10).Gap(4).AlignItems(ui.Center).Shrink(0).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					field.SearchBar(c.Key("posts-filter"), &a.postSearchQuery, field.SearchBarProps{
						Placeholder: a.t("list.searchSitePlaceholder"),
						Variant:     field.InputFilled,
						Size:        theme.Small,
					})
				})
				if toolbarIconBtn(c, "posts-filter-close", lucide.X(), a.t("list.closeFilter")).Clicked() {
					a.listSearchOpen = false
					a.postSearchQuery = ""
				}
			})
		}

		ui.Scroll(c).TrackScroll(&a.postsListScroll).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).PaddingX(8).PaddingY(6).Gap(0).Children(func() {
				if len(filteredDrafts) > 0 {
					ui.Text(c, a.tf("list.draftsHeading", len(filteredDrafts))).
						Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted).Padding(2, 10, 4, 24)
					for _, d := range filteredDrafts {
						draft := d
						title := a.fallbackTitle(draft.Title)
						selected := a.editing && a.activeDraftID == draft.ID
						row := articleRow(c, articleRowProps{
							key:         "draft-" + draft.ID,
							ariaLabel:   "✎ " + title,
							title:       title,
							summary:     excerptText(draft.Content, 80),
							dateText:    a.formatRelativeDate(draft.Modified),
							selected:    selected,
							isDraft:     true,
							attachments: len(draft.Attachments),
							locale:      a.Locale(),
						}, pal).ContextMenu(a.draftContextMenu(draft))
						if row.Clicked() {
							a.guardUnsaved(func() { a.openDraft(draft) })
						}
						if !selected {
							ui.Box(c).Padding(0, 12, 0, 24).AlignSelf(ui.Stretch).Children(func() { hairlineH(c, pal) })
						}
					}
				}

				if len(pendingArticles) > 0 {
					topPad := float32(2)
					if len(filteredDrafts) > 0 {
						topPad = 10
					}
					ui.Text(c, a.tf("list.pendingHeading", len(pendingArticles))).
						Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted).Padding(topPad, 10, 4, 24)
					for _, entry := range pendingArticles {
						renderArticleItem(entry)
					}
				}

				if len(publishedArticles) > 0 && (len(filteredDrafts) > 0 || len(pendingArticles) > 0) {
					ui.Text(c, a.t("list.publishedHeading")).
						Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted).Padding(10, 10, 4, 24)
				}

				if totalVisible == 0 {
					ui.Box(c).PaddingY(32).AlignSelf(ui.Stretch).Children(func() {
						display.Empty(c, display.EmptyProps{
							Icon:        lucide.FileText(),
							Title:       a.t("list.emptyPostsTitle"),
							Description: a.t("list.emptyPostsDesc"),
						})
					})
				}

				for _, entry := range publishedArticles {
					renderArticleItem(entry)
				}
			})
		})
	})
}
