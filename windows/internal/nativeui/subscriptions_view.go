package nativeui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	lobemd "github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"windows/internal/feeds"
	"windows/internal/store"
)

type subItemEntry struct {
	subURL    string
	subTitle  string
	item      feeds.Item
	effective string
}

func subscriptionTitle(s store.Subscription) string {
	if strings.TrimSpace(s.CustomTitle) != "" {
		return s.CustomTitle
	}
	if strings.TrimSpace(s.Feed.Title) != "" {
		return s.Feed.Title
	}
	return s.URL
}

func feedItemKey(item feeds.Item) string {
	if item.Key != "" {
		return item.Key
	}
	if item.ID != "" {
		return item.ID
	}
	if item.Link != "" {
		return item.Link
	}
	return item.Title
}

func subscriptionExcerptSource(item feeds.Item) string {
	if strings.TrimSpace(item.Content) != "" {
		return item.Content
	}
	return item.Description
}

func (a *App) subscriptionExcerpt(item feeds.Item) string {
	source := subscriptionExcerptSource(item)
	if summary, ok := a.subExcerpts[source]; ok {
		return summary
	}
	summary := excerptText(htmlToReadableMarkdown(source), 80)
	if a.subExcerpts == nil {
		a.subExcerpts = make(map[string]string)
	}
	a.subExcerpts[source] = summary
	return summary
}

func (a *App) totalTodayCount() int {
	return a.subscriptionStats().byDay[localDateKey(time.Now())]
}

func (a *App) totalUnreadCount() int {
	return a.subscriptionStats().unread
}

func (a *App) totalStarredCount() int {
	return a.subscriptionStats().starred
}

func (a *App) openSubscriptionView(mode viewMode, subURL string) {
	a.mode = mode
	a.editing = false
	a.selectedSubURL = subURL
	a.selectedSubItemSubURL = ""
	a.selectedSubItemKey = ""
	a.subSearchQuery = ""
	a.listSearchOpen = false
	a.listFilter = listFilterAll
	a.starTypeFilter = -1
	a.subScroll = ui.ListState{}
	a.clearStatus()
	items := a.visibleSubscriptionItems()
	if len(items) > 0 {
		a.selectSubItem(items[0].subURL, items[0].effective)
	}
}

func (a *App) visibleSubscriptionItems() []subItemEntry {
	return a.visibleSubscriptionList().items
}

func (a *App) visibleSubscriptionList() *subscriptionList {
	key := subscriptionListKey{mode: a.mode, filter: a.listFilter, starType: a.starTypeFilter, address: a.selectedSubURL, query: a.subSearchQuery}
	if a.mode == viewToday {
		key.day = localDateKey(time.Now())
	}
	if a.subList != nil && a.subList.key == key {
		return a.subList
	}
	query := strings.ToLower(strings.TrimSpace(key.query))
	dates := a.subscriptionStats().dates
	result := &subscriptionList{key: key}
	seen := make(map[subscriptionRowKey]int)
	for _, s := range a.subscriptions {
		if a.mode == viewSubscription && s.URL != a.selectedSubURL {
			continue
		}
		stitle := subscriptionTitle(s)
		for _, item := range s.Feed.Items {
			if a.mode == viewToday {
				date := dates[item.Published]
				if date.IsZero() || localDateKey(date) != key.day {
					continue
				}
			}
			if a.mode == viewUnread && item.Read {
				continue
			}
			if a.mode == viewStarred {
				if !item.Starred {
					continue
				}
				if a.starTypeFilter >= 0 && item.StarType != a.starTypeFilter {
					continue
				}
			}
			if a.listFilter == listFilterUnread && item.Read {
				continue
			}
			if a.listFilter == listFilterStarred {
				if !item.Starred {
					continue
				}
				if a.starTypeFilter >= 0 && item.StarType != a.starTypeFilter {
					continue
				}
			}
			if query != "" {
				hay := strings.ToLower(item.Title + " " + stitle)
				if !strings.Contains(hay, query) {
					continue
				}
			}
			if !item.Read {
				result.unread++
			}
			itemKey := feedItemKey(item)
			result.items = append(result.items, subItemEntry{
				subURL:    s.URL,
				subTitle:  stitle,
				item:      item,
				effective: itemKey,
			})
			rowKey := subscriptionRowKey{address: s.URL, item: itemKey}
			repeat := seen[rowKey]
			seen[rowKey] = repeat + 1
			rowKey.repeat = repeat
			result.rowKeys = append(result.rowKeys, rowKey)
		}
	}
	a.subList = result
	return result
}

func (a *App) currentSubItem() (*subItemEntry, bool) {
	for _, s := range a.subscriptions {
		if s.URL != a.selectedSubItemSubURL {
			continue
		}
		for _, item := range s.Feed.Items {
			k := feedItemKey(item)
			if k == a.selectedSubItemKey {
				e := subItemEntry{subURL: s.URL, subTitle: subscriptionTitle(s), item: item, effective: k}
				return &e, true
			}
		}
	}
	return nil, false
}

func (a *App) currentSubscription() *store.Subscription {
	for i := range a.subscriptions {
		if a.subscriptions[i].URL == a.selectedSubURL {
			return &a.subscriptions[i]
		}
	}
	return nil
}

func (a *App) selectSubItem(subURL, itemKey string) {
	a.selectedSubItemSubURL = subURL
	a.selectedSubItemKey = itemKey
	a.subReaderScroll.Y = 0
	if cur, ok := a.currentSubItem(); ok && !cur.item.Read && a.backend != nil {
		_ = a.setSubscriptionRead(subURL, itemKey, true)
	}
}

func (a *App) viewSubscriptionWorkspace(c *ui.Context) {
	if a.postsCollapsed {
		a.viewSubscriptionReader(c)
		return
	}
	ui.Split(c.Key("sub-split"), &a.postsPanelWidth,
		func() { a.viewSubscriptionItemsList(c) },
		func() { a.viewSubscriptionReader(c) },
	).SplitReset(276).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)
}

func (a *App) viewSubscriptionItemsList(c *ui.Context) {
	pal := a.pal
	heading := a.t("list.subDefaultHeading")
	var refreshError string
	switch a.mode {
	case viewToday:
		heading = a.t("nav.today")
	case viewUnread:
		heading = a.t("nav.unread")
	case viewStarred:
		heading = a.t("nav.starred")
	case viewSubscription:
		if sub := a.currentSubscription(); sub != nil {
			heading = subscriptionTitle(*sub)
			refreshError = sub.LastError
		}
	}

	list := a.visibleSubscriptionList()
	items, unreadCount := list.items, list.unread
	subtitle := a.tf("list.articleCount", len(items))
	if unreadCount > 0 {
		subtitle = a.tf("list.unreadTotalCount", unreadCount, len(items))
	}
	if a.listFilter != listFilterAll {
		subtitle += a.t("filter.suffix")
	}

	ui.Column(c).Fill().MinWidth(240).Background(pal.canvas).Children(func() {
		// Full-height Column 2 integrated 44px header (macOS navigationTitle + navigationSubtitle + filter menu).
		a.viewListPaneHeader(c, heading, subtitle, true)

		if refreshError != "" {
			ui.Text(c, a.tf("status.refreshSubErr", refreshError)).
				Padding(6, 12, 6, 12).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}

		if a.listSearchOpen {
			ui.Row(c).Padding(8, 10, 4, 10).Gap(4).AlignItems(ui.Center).Shrink(0).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					field.SearchBar(c.Key("sub-filter"), &a.subSearchQuery, field.SearchBarProps{
						Placeholder: a.t("list.searchSubPlaceholder"),
						Variant:     field.InputFilled,
						Size:        theme.Small,
					})
				})
				if toolbarIconBtn(c, "sub-filter-close", lucide.X(), a.t("list.closeFilter")).Clicked() {
					a.listSearchOpen = false
					a.subSearchQuery = ""
				}
			})
		}

		if len(items) == 0 {
			ui.Box(c).PaddingY(38).PaddingX(8).AlignSelf(ui.Stretch).Children(func() {
				display.Empty(c, display.EmptyProps{
					Icon:        lucide.Inbox(),
					Title:       a.t("list.emptySubTitle"),
					Description: a.t("list.emptySubDesc"),
				})
			})
			return
		}
		a.subScroll.Key = func(i int) any { return list.rowKeys[i] }
		ui.List(c, &a.subScroll, len(items), func(i int) {
			entry := items[i]
			var top, bottom float32
			if i == 0 {
				top = 6
			}
			if i == len(items)-1 {
				bottom = 6
			}
			ui.Column(c).Padding(top, 8, bottom, 8).Gap(0).AlignSelf(ui.Stretch).Children(func() {
				subURL, key := entry.subURL, entry.effective
				title := a.fallbackTitle(entry.item.Title)
				selected := a.selectedSubItemSubURL == subURL && a.selectedSubItemKey == key
				sourceLabel := ""
				if a.mode != viewSubscription {
					sourceLabel = entry.subTitle
				}
				row := articleRow(c, articleRowProps{
					key:         "subitem-" + subURL + "-" + key,
					ariaLabel:   title,
					title:       title,
					summary:     a.subscriptionExcerpt(entry.item),
					dateText:    a.formatFeedDate(entry.item.Published),
					sourceLabel: sourceLabel,
					selected:    selected,
					starred:     entry.item.Starred,
					starType:    entry.item.StarType,
					unread:      !entry.item.Read,
					locale:      a.Locale(),
				}, pal).ContextMenu(a.subItemContextMenu(entry))
				if row.Clicked() {
					a.selectSubItem(subURL, key)
				}
				if !selected {
					ui.Box(c).Padding(0, 12, 0, 24).AlignSelf(ui.Stretch).Children(func() { hairlineH(c, pal) })
				}
			})
		}).Grow(1).MinHeight(0)
	})
}

func (a *App) viewSubscriptionReader(c *ui.Context) {
	pal := a.pal
	ui.Column(c).Fill().Background(pal.canvas).Children(func() {
		a.viewDetailToolbar(c, true)
		cur, ok := a.currentSubItem()
		if !ok {
			ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Background(pal.canvas).Center().Children(func() {
				display.Empty(c, display.EmptyProps{
					Icon:        lucide.BookOpen(),
					Title:       a.t("reader.subEmptyTitle"),
					Description: a.t("reader.subEmptyDesc"),
				})
			})
			return
		}

		baseURL := a.subscriptionBaseURL(*cur)

		// Optional embedded WebView original webpage mode (matching macOS Planet).
		if a.subShowWebView && a.newWebView != nil && strings.TrimSpace(cur.item.Link) != "" {
			if a.subWebView == nil {
				if wv, err := a.newWebView(); err == nil && wv != nil {
					a.subWebView = wv
				} else {
					a.subShowWebView = false
				}
			}
			if a.subWebView != nil {
				targetURL := strings.TrimSpace(cur.item.Link)
				if a.subWebViewURL != targetURL {
					a.subWebViewURL = targetURL
					_ = a.subWebView.LoadURL(targetURL)
				}
				ui.Box(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Background(pal.canvas).Children(func() {
					if a.subWebView.Native() != nil {
						ui.WebView(c, a.subWebView.Native()).Fill()
					} else {
						ui.Column(c).Fill().Center().Children(func() {
							ui.Text(c, a.tf("reader.webPreviewPrefix", targetURL)).Font(macPlanetFont).FontSize(13).TextColor(pal.muted)
						})
					}
				})
				return
			}
		}

		mdBody := a.subscriptionReaderContent(*cur, baseURL)

		colW := a.detailColumnWidth(c, 740)
		ui.Scroll(c).TrackScroll(&a.subReaderScroll).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Background(pal.canvas).Children(func() {
			ui.Column(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).PaddingX(36).PaddingY(28).Children(func() {
				ui.Column(c).Width(colW).Gap(12).Children(func() {
					ui.Text(c, a.fallbackTitle(cur.item.Title)).Font(macPlanetFont).FontSize(28).FontWeight(600).LetterSpacing(-0.015).TextColor(pal.ink)
					meta := cur.subTitle
					if cur.item.Published != "" {
						meta += "   ·   " + cur.item.Published
					}
					ui.Text(c, meta).Font(macPlanetFont).FontSize(12.5).TextColor(pal.muted)
					if cur.item.Link != "" {
						ui.Text(c, cur.item.Link).Font(macPlanetFont).FontSize(11).TextColor(pal.muted)
					}
					hairlineH(c, pal)
					if strings.TrimSpace(mdBody) == "" {
						display.Empty(c, display.EmptyProps{
							Icon:  lucide.FileText(),
							Title: a.t("reader.subNoContent"),
						})
					} else {
						a.viewMarkdownWithFlowcharts(c, "sub-md-"+cur.effective, mdBody, lobemd.MarkdownProps{
							FontSize:              15,
							LineHeight:            1.8,
							HeaderMultiple:        0.65,
							MarginMultiple:        1.2,
							FullFeaturedCodeBlock: true,
							LoadImage:             a.markdownImageLoader(baseURL, nil),
						}, pal)
					}
				})
			})
		})
	})
}

func (a *App) viewFollowModal(c *ui.Context) {
	pal := a.pal
	pending := a.subscriptionTaskIs(followTask)
	primary := a.t("dialog.follow.primary")
	if pending {
		primary = ""
	}
	if macSheet(c, &a.followModalOpen, macSheetProps{
		Title:        a.t("dialog.follow.title"),
		Width:        440,
		PrimaryText:  primary,
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(c, a.t("dialog.follow.hint")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		if ui.TextInput(c.Key("follow-addr"), &a.followAddress).Placeholder(a.t("dialog.follow.placeholder")).Label(a.t("dialog.follow.label")).AutoFocus().AlignSelf(ui.Stretch).Disabled(pending).Submitted() {
			a.submitFollow()
		}
		if pending {
			ui.Text(c, a.t("dialog.subFetching")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		} else if a.followErr != "" {
			ui.Text(c, a.followErr).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		a.submitFollow()
	}
	if pending && !a.followModalOpen {
		a.cancelSubscriptionTask()
	}
}

func (a *App) submitFollow() {
	if !a.followModalOpen || a.subscriptionTaskIs(followTask) {
		return
	}
	addr := strings.TrimSpace(a.followAddress)
	if addr == "" {
		a.followErr = a.t("dialog.follow.addrRequired")
		return
	}
	backend := a.backend
	if a.startSubscriptionTask(followTask, func(ctx context.Context) func() {
		update, err := backend.FollowContext(ctx, addr)
		return func() {
			if err != nil {
				a.followErr = err.Error()
				return
			}
			a.followModalOpen = false
			a.reloadSubscriptions()
			sub := update.Subscription
			a.openSubscriptionView(viewSubscription, sub.URL)
			a.setStatus(a.tf("status.followed", subscriptionTitle(sub)))
			a.loadSubscriptionIcon(update.FinishIcon)
		}
	}) {
		a.followErr = ""
	} else {
		a.followErr = a.t("status.subscriptionBusy")
	}
}

func (a *App) viewEditSubscriptionModal(c *ui.Context) {
	pal := a.pal
	pending := a.subscriptionTaskIs(editSubscriptionTask)
	primary := a.t("dialog.editSub.primary")
	if pending {
		primary = ""
	}
	if macSheet(c, &a.editSubOpen, macSheetProps{
		Title:        a.t("dialog.editSub.title"),
		Width:        460,
		PrimaryText:  primary,
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			macField(c, a.t("dialog.editSub.addrField"), "", pal, func() {
				ui.TextInput(c.Key("edit-sub-url"), &a.editSubNewURL).Label(a.t("dialog.editSub.addrField")).AlignSelf(ui.Stretch).Disabled(pending)
			})
			macField(c, a.t("dialog.editSub.customTitleField"), "", pal, func() {
				ui.TextInput(c.Key("edit-sub-title"), &a.editSubTitle).Placeholder(a.t("dialog.editSub.customTitlePlaceholder")).Label(a.t("dialog.editSub.customTitleField")).AlignSelf(ui.Stretch).Disabled(pending)
			})
		})
		if pending {
			ui.Text(c, a.t("dialog.subFetching")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		} else if a.editSubErr != "" {
			ui.Text(c, a.editSubErr).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		a.submitSubscriptionEdit()
	}
	if pending && !a.editSubOpen {
		a.cancelSubscriptionTask()
	}
}

func (a *App) submitSubscriptionEdit() {
	if !a.editSubOpen || a.subscriptionTaskIs(editSubscriptionTask) {
		return
	}
	oldURL, newURL, title := a.editSubOldURL, strings.TrimSpace(a.editSubNewURL), strings.TrimSpace(a.editSubTitle)
	backend := a.backend
	if a.startSubscriptionTask(editSubscriptionTask, func(ctx context.Context) func() {
		update, err := backend.UpdateSubscriptionContext(ctx, oldURL, newURL, title)
		return func() {
			if err != nil {
				a.editSubErr = err.Error()
				return
			}
			a.editSubOpen = false
			a.reloadSubscriptions()
			sub := update.Subscription
			if sub.URL != oldURL && a.mode == viewSubscription && a.selectedSubURL == oldURL {
				a.openSubscriptionView(viewSubscription, sub.URL)
			}
			a.setStatus(a.tf("status.subUpdated", subscriptionTitle(sub)))
			a.loadSubscriptionIcon(update.FinishIcon)
		}
	}) {
		a.editSubErr = ""
	} else {
		a.editSubErr = a.t("status.subscriptionBusy")
	}
}

func (a *App) viewUnfollowDialog(c *ui.Context) {
	if macConfirmSheet(c, &a.unfollowOpen,
		a.t("dialog.unfollow.title"),
		a.tf("dialog.unfollow.message", a.fallbackTitle(a.unfollowTitle)),
		a.t("common.cancel"), a.t("dialog.unfollow.confirm"), true, a.pal) {
		if a.backend != nil && a.unfollowURL != "" {
			a.unfollowSubscription(a.unfollowURL)
		}
		a.unfollowURL = ""
		a.unfollowTitle = ""
	} else if !a.unfollowOpen {
		a.unfollowURL = ""
		a.unfollowTitle = ""
	}
}

func (a *App) openGlobalSearch() {
	a.searchModalOpen = true
	a.searchErr = ""
}

func (a *App) runGlobalSearch() {
	q := strings.TrimSpace(a.searchQuery)
	if q == "" {
		a.searchResults = nil
		a.searchErr = ""
		return
	}
	res, err := a.backend.SearchArticles(q)
	if err != nil {
		a.searchErr = err.Error()
		a.searchResults = nil
		return
	}
	a.searchErr = ""
	a.searchResults = res
}

func (a *App) viewGlobalSearchModal(c *ui.Context) {
	pal := a.pal
	macSheet(c, &a.searchModalOpen, macSheetProps{
		Title:        a.t("dialog.search.title"),
		Width:        560,
		CancelText:   a.t("common.close"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).AlignSelf(ui.Stretch).Children(func() {
			if ui.TextInput(c.Key("global-search-input"), &a.searchQuery).Placeholder(a.t("dialog.search.placeholder")).Label(a.t("dialog.search.label")).AutoFocus().Grow(1).Submitted() {
				a.runGlobalSearch()
			}
			if macPrimaryButtonSmall(c, "global-search-go", a.t("common.search"), pal) {
				a.runGlobalSearch()
			}
		})
		if a.searchErr != "" {
			ui.Text(c, a.searchErr).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
		ui.Scroll(c).Height(300).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				if len(a.searchResults) == 0 {
					ui.Text(c, a.t("dialog.search.hint")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
				}
				for i, r := range a.searchResults {
					res := r
					label := fmt.Sprintf("%s  ·  %s", a.fallbackTitle(res.Title), a.fallbackTitle(res.SourceName))
					if interactiveRow(c, fmt.Sprintf("search-res-%d", i), label, pal.subtle, pal.hover, pal.active).
						Radius(6).Padding(8, 10, 8, 10).
						Children(func() {
							ui.Column(c).Gap(2).Grow(1).MinWidth(0).Children(func() {
								ui.Text(c, label).Font(macPlanetFont).FontSize(13).FontWeight(500).TextColor(pal.ink).MaxLines(1).Ellipsis("…")
								if strings.TrimSpace(res.Snippet) != "" {
									ui.Text(c, res.Snippet).Font(macPlanetFont).FontSize(11.5).TextColor(pal.muted).MaxLines(2).Ellipsis("…")
								}
							})
						}).Clicked() {
						a.searchModalOpen = false
						a.jumpToSearchResult(res)
					}
				}
			})
		})
	})
}

func (a *App) openRelatedArticles(siteID, articleID, subURL, itemKey, title string) {
	a.relatedTitle = title
	a.relatedErr = ""
	a.relatedResults = nil
	a.relatedModalOpen = true
	if a.backend == nil {
		return
	}
	res, err := a.backend.RelatedArticles(siteID, articleID, subURL, itemKey)
	if err != nil {
		a.relatedErr = err.Error()
		return
	}
	a.relatedResults = res
}

func (a *App) viewRelatedArticlesModal(c *ui.Context) {
	pal := a.pal
	macSheet(c, &a.relatedModalOpen, macSheetProps{
		Title:        a.t("dialog.related.title"),
		Width:        500,
		CancelText:   a.t("common.close"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if a.relatedTitle != "" {
			ui.Text(c, a.tf("dialog.related.prompt", a.relatedTitle)).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
		}
		if a.relatedErr != "" {
			ui.Text(c, a.relatedErr).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
		ui.Scroll(c).Height(260).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				if len(a.relatedResults) == 0 && a.relatedErr == "" {
					ui.Text(c, a.t("dialog.related.empty")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted)
				}
				for i, r := range a.relatedResults {
					res := r
					label := fmt.Sprintf("%s  ·  %s", a.fallbackTitle(res.Title), a.fallbackTitle(res.SourceName))
					if interactiveRow(c, fmt.Sprintf("related-res-%d", i), label, pal.subtle, pal.hover, pal.active).
						Radius(6).Padding(8, 10, 8, 10).
						Children(func() {
							ui.Text(c, label).Font(macPlanetFont).FontSize(13).FontWeight(500).TextColor(pal.ink).MaxLines(1).Ellipsis("…")
						}).Clicked() {
						a.relatedModalOpen = false
						a.jumpToSearchResult(res)
					}
				}
			})
		})
	})
}

func (a *App) jumpToSearchResult(res store.SearchResult) {
	if res.SiteID != "" && res.ArticleID != "" {
		a.guardUnsaved(func() { a.openArticleForRead(res.SiteID, res.ArticleID) })
		return
	}
	if res.SubscriptionURL != "" && res.ItemKey != "" {
		a.guardUnsaved(func() {
			a.mode = viewSubscription
			a.selectedSubURL = res.SubscriptionURL
			a.selectSubItem(res.SubscriptionURL, res.ItemKey)
		})
	}
}

// subscriptionBaseURL computes the best HTTP(S) base URL for resolving relative
// image/link references in a subscription item, supporting both normal web feeds
// and Planet/IPFS/ENS subscriptions (via local Kubo gateway or public gateway).
func (a *App) subscriptionBaseURL(cur subItemEntry) string {
	if cid := strings.TrimSpace(cur.item.ContentCID); cid != "" {
		gw := a.publicGatewayBaseURL()
		if a.ipfsModal.status.Running && strings.TrimSpace(a.ipfsModal.status.Gateway) != "" {
			gw = strings.TrimRight(strings.TrimSpace(a.ipfsModal.status.Gateway), "/")
		}
		parts := []string{gw, "ipfs", cid}
		if p := strings.Trim(strings.TrimSpace(cur.item.ContentPath), "/"); p != "" {
			parts = append(parts, p)
		}
		if id := strings.Trim(strings.TrimSpace(cur.item.ArticleID), "/"); id != "" {
			parts = append(parts, id)
		}
		return strings.Join(parts, "/") + "/"
	}
	if link := strings.TrimSpace(cur.item.Link); strings.HasPrefix(strings.ToLower(link), "http://") || strings.HasPrefix(strings.ToLower(link), "https://") {
		return link
	}
	if sub := strings.TrimSpace(cur.subURL); strings.HasPrefix(strings.ToLower(sub), "http://") || strings.HasPrefix(strings.ToLower(sub), "https://") {
		return sub
	}
	return strings.TrimSpace(cur.item.Link)
}
