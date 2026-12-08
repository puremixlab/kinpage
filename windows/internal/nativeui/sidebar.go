package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/store"
)

func (a *App) viewSidebar(c *ui.Context) {
	pal := a.pal
	ui.Column(c).Fill().MinWidth(220).Background(pal.sidebar).Children(func() {
		// Full-height Column 1 integrated 44px top bar (macOS PlanetSidebarView.toolbar).
		a.viewSidebarHeader(c)

		ui.Scroll(c).TrackScroll(&a.sidebarScroll).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).PaddingX(10).PaddingY(4).Gap(2).Children(func() {
				// 0. Pinned top-level primary entry: Writing Desk (写作台).
				navIconColor := func(selected bool) ui.Color {
					if selected {
						return pal.ink
					}
					return pal.secondary
				}
				if sidebarNavRow(c, "nav-overview", a.t("nav.overview"), a.mode == viewOverview, 0, func() {
					smartFeedIcon(c, lucide.LayoutGrid(), navIconColor(a.mode == viewOverview))
				}, pal) {
					a.guardUnsaved(func() {
						a.mode = viewOverview
						a.editing = false
						a.clearStatus()
						a.Reload()
					})
				}
				ui.Box(c).Height(6)
				ui.Box(c).PaddingX(6).AlignSelf(ui.Stretch).Children(func() { hairlineH(c, pal) })
				ui.Box(c).Height(6)

				// 1. Smart Feeds (阅读) — unified Lucide outline icons matching the nav rail and toolbars.
				ui.Text(c, a.t("nav.reading")).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted).PaddingX(8).PaddingY(3)
				if sidebarNavRow(c, "nav-today", a.t("nav.today"), a.mode == viewToday, a.totalTodayCount(), func() {
					smartFeedIcon(c, lucide.Sun(), navIconColor(a.mode == viewToday))
				}, pal) {
					a.guardUnsaved(func() { a.openSubscriptionView(viewToday, "") })
				}
				if sidebarNavRow(c, "nav-unread", a.t("nav.unread"), a.mode == viewUnread, a.totalUnreadCount(), func() {
					smartFeedIcon(c, lucide.CircleDot(), navIconColor(a.mode == viewUnread))
				}, pal) {
					a.guardUnsaved(func() { a.openSubscriptionView(viewUnread, "") })
				}
				if sidebarNavRow(c, "nav-starred", a.t("nav.starred"), a.mode == viewStarred, a.totalStarredCount(), func() {
					smartFeedIcon(c, lucide.Star(), navIconColor(a.mode == viewStarred))
				}, pal) {
					a.guardUnsaved(func() { a.openSubscriptionView(viewStarred, "") })
				}

				// 2. My Planets (我的站点) with contextual '+' to create a site.
				ui.Box(c).Height(12)
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(3, 4, 3, 8).Children(func() {
					ui.Text(c, a.t("nav.mySites")).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted)
					addSiteBtn := ui.ButtonBase(c.Key("sidebar-new-site")).Label(a.t("nav.newSiteEllipsis")).
						Size(20, 20).Radius(5).Center().Cursor(ui.CursorPointer).
						Tooltip(a.t("dashboard.newSiteTooltip")).Transition(rowHoverTransition)
					iconColor := pal.muted
					if addSiteBtn.Pressed() {
						addSiteBtn.Background(pal.active)
						iconColor = pal.ink
					} else if addSiteBtn.Hovered() || addSiteBtn.FocusVisible() {
						addSiteBtn.Background(pal.hover)
						iconColor = pal.ink
					}
					addSiteBtn.Children(func() {
						ui.Icon(c, lucide.Plus()).Size(12.5, 12.5).TextColor(iconColor)
					})
					if addSiteBtn.Clicked() {
						a.newSiteName = ""
						a.newSiteAbout = ""
						a.createSiteError = ""
						a.createSiteOpen = true
					}
				})
				var activeSites, archivedSites []struct {
					idx  int
					site store.Site
				}
				for i, site := range a.orderedSites() {
					if site.Archived {
						archivedSites = append(archivedSites, struct {
							idx  int
							site store.Site
						}{i, site})
					} else {
						activeSites = append(activeSites, struct {
							idx  int
							site store.Site
						}{i, site})
					}
				}
				if len(activeSites) == 0 {
					ui.Text(c, a.t("nav.noSites")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted).PaddingX(8).PaddingY(4)
				}
				for _, entry := range activeSites {
					idx, s := entry.idx, entry.site
					siteID, siteName := s.ID, a.fallbackTitle(s.Name)
					selected := a.mode == viewSite && a.selectedSiteID == siteID
					pubActive, pubQueued, _ := a.sitePublishStatus(siteID)
					statusLabel := ""
					if pubActive {
						statusLabel = a.t("publish.badge.publishing")
					} else if pubQueued {
						statusLabel = a.t("publish.badge.queued")
					}
					row := sidebarNavRowWithStatusElem(c, "site-"+siteID, siteName, selected, 0, statusLabel, pubActive, func() {
						a.siteAvatar(c, s, idx, 24)
					}, pal).ContextMenu(a.sidebarSiteContextMenu(c, s))
					if row.Clicked() {
						a.guardUnsaved(func() { a.selectSite(siteID) })
					}
				}
				if len(archivedSites) > 0 {
					ui.Box(c).Height(6)
					toggle := ui.ButtonBase(c.Key("toggle-archived-sites")).Label(a.t("nav.archivedSites")).
						AlignSelf(ui.Stretch).PaddingX(8).PaddingY(4).Radius(6).Cursor(ui.CursorPointer)
					if toggle.Hovered() {
						toggle.Background(pal.hover)
					}
					toggle.Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
							chev := lucide.ChevronRight()
							if a.archivedExpanded {
								chev = lucide.ChevronDown()
							}
							ui.Icon(c, chev).Size(12, 12).TextColor(pal.muted)
							ui.Text(c, a.tf("nav.archivedCount", len(archivedSites))).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted)
						})
					})
					if toggle.Clicked() {
						a.archivedExpanded = !a.archivedExpanded
					}
					if a.archivedExpanded {
						for _, entry := range archivedSites {
							idx, s := entry.idx, entry.site
							siteID, siteName := s.ID, a.fallbackTitle(s.Name)
							selected := a.mode == viewSite && a.selectedSiteID == siteID
							pubActive, pubQueued, _ := a.sitePublishStatus(siteID)
							statusLabel := ""
							if pubActive {
								statusLabel = a.t("publish.badge.publishing")
							} else if pubQueued {
								statusLabel = a.t("publish.badge.queued")
							}
							row := sidebarNavRowWithStatusElem(c, "site-"+siteID, siteName, selected, 0, statusLabel, pubActive, func() {
								a.siteAvatar(c, s, idx, 24)
							}, pal).ContextMenu(a.sidebarSiteContextMenu(c, s))
							if row.Clicked() {
								a.guardUnsaved(func() { a.selectSite(siteID) })
							}
						}
					}
				}

				// 3. Following Planets (关注) with contextual '+' to follow a site.
				ui.Box(c).Height(12)
				ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(3, 4, 3, 8).Children(func() {
					ui.Text(c, a.t("nav.following")).Font(macPlanetFont).FontSize(11).FontWeight(600).TextColor(pal.muted)
					followBtn := ui.ButtonBase(c.Key("sidebar-follow-site")).Label(a.t("nav.followSiteEllipsis")).
						Size(20, 20).Radius(5).Center().Cursor(ui.CursorPointer).
						Tooltip(a.t("dialog.follow.title")).Transition(rowHoverTransition)
					iconColor := pal.muted
					if followBtn.Pressed() {
						followBtn.Background(pal.active)
						iconColor = pal.ink
					} else if followBtn.Hovered() || followBtn.FocusVisible() {
						followBtn.Background(pal.hover)
						iconColor = pal.ink
					}
					followBtn.Children(func() {
						ui.Icon(c, lucide.Plus()).Size(12.5, 12.5).TextColor(iconColor)
					})
					if followBtn.Clicked() {
						a.followAddress = ""
						a.followErr = ""
						a.followModalOpen = true
					}
				})
				if len(a.subscriptions) == 0 {
					ui.Text(c, a.t("nav.noFollowing")).Font(macPlanetFont).FontSize(12).TextColor(pal.muted).PaddingX(8).PaddingY(4)
				}
				for _, sub := range a.orderedSubscriptions() {
					s := sub
					subURL, title := s.URL, subscriptionTitle(s)
					unread := 0
					for _, item := range s.Feed.Items {
						if !item.Read {
							unread++
						}
					}
					selected := a.mode == viewSubscription && a.selectedSubURL == subURL
					row := sidebarNavRowElem(c, "sub-"+subURL, title, selected, unread, func() {
						a.subAvatar(c, s, 24, pal)
					}, pal).ContextMenu(a.sidebarSubContextMenu(s))
					if row.Clicked() {
						a.guardUnsaved(func() { a.openSubscriptionView(viewSubscription, subURL) })
					}
				}
			})
		})
	})
}
