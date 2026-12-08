package nativeui

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/publicgateway"
)

const macTopBarHeight float32 = 44

func (a *App) topBarHeight(c *ui.Context) float32 {
	bar := c.TitleBar()
	if bar.Height > macTopBarHeight {
		return bar.Height
	}
	return macTopBarHeight
}

func (a *App) topBarRightPad(c *ui.Context) float32 {
	bar := c.TitleBar()
	if bar.Right > 0 {
		return bar.Right + 10
	}
	return 14
}

func (a *App) topBarLeftPad(c *ui.Context) float32 {
	bar := c.TitleBar()
	if bar.Left > 0 {
		return bar.Left + 10
	}
	return 10
}

// viewSidebarHeader renders the 44px top bar integrated seamlessly into Column 1 (Sidebar):
// Brand icon + title on left, Sidebar collapse toggle on right.
func (a *App) viewSidebarHeader(c *ui.Context) {
	pal := a.pal
	h := a.topBarHeight(c)
	leftPad := float32(12)

	ui.Row(c).Height(h).Shrink(0).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).
		Background(pal.sidebar).Padding(0, 8, 0, leftPad).DragWindow().Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Box(c).Size(22, 22).Center().Shrink(0).Children(func() {
				ui.Icon(c, iconPlanet).Size(17, 17).TextColor(pal.ink)
			})
			ui.Text(c, "Kinpage").Font(macPlanetFont).FontSize(14).FontWeight(600).TextColor(pal.ink).NoWrap()
		})
		if toolbarIconBtn(c, "tb-toggle-sidebar", lucide.PanelLeftClose(), a.t("nav.collapseSidebar")).Clicked() {
			a.sidebarCollapsed = true
		}
	})
}

// viewListPaneHeader renders the 44px top bar integrated into Column 2 (ArticleListView),
// matching macOS navigationTitle + navigationSubtitle + filter menu icon.
func (a *App) viewListPaneHeader(c *ui.Context, title, subtitle string, isSubMode bool) {
	pal := a.pal
	h := a.topBarHeight(c)
	leftPad := float32(14)
	if a.sidebarCollapsed {
		leftPad = a.topBarLeftPad(c)
	}

	ui.Row(c).Height(h).Shrink(0).AlignSelf(ui.Stretch).AlignItems(ui.Center).Gap(8).
		Background(pal.canvas).Padding(0, 10, 0, leftPad).DragWindow().Children(func() {
		if a.sidebarCollapsed {
			if toolbarIconBtn(c, "tb-expand-sidebar", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).Clicked() {
				a.sidebarCollapsed = false
			}
		}
		ui.Row(c).AlignItems(ui.Center).Gap(8).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, title).Font(macPlanetFont).FontSize(15).FontWeight(600).LetterSpacing(-0.01).
				TextColor(pal.ink).MaxLines(1).Ellipsis("…").Tooltip(title)
			if subtitle != "" {
				pillBg := pal.subtle
				pillBorder := pal.line
				pillFg := pal.muted
				if a.listFilter != listFilterAll {
					pillBg = pal.accent.Alpha(0.10)
					pillBorder = pal.accent.Alpha(0.28)
					pillFg = pal.accent
				}
				ui.Box(c).Height(20).Padding(0, 7, 0, 7).Radius(10).
					Background(pillBg).Border(0.5, pillBorder).
					Center().Shrink(0).Tooltip(subtitle).Children(func() {
					ui.Text(c, subtitle).Font(macPlanetFont).FontSize(11).FontWeight(500).
						FontFeatures("tnum").TextColor(pillFg).NoWrap()
				})
			}
		})

		filterColor := pal.secondary
		if a.listFilter != listFilterAll {
			filterColor = pal.accent
		}
		toolbarIconBtnColored(c, "list-filter-menu", lucide.ListFilter(), filterColor, a.t("filter.tooltip"), pal).Menu(func(m *ui.Menu) {
			if m.Item(a.t("common.all")).Radio(a.listFilter == listFilterAll && a.starTypeFilter < 0).Chosen() {
				a.listFilter = listFilterAll
				a.starTypeFilter = -1
			}
			if isSubMode {
				if m.Item(a.t("filter.unread")).Radio(a.listFilter == listFilterUnread).Chosen() {
					a.listFilter = listFilterUnread
					a.starTypeFilter = -1
				}
				if m.Item(a.t("filter.starred")).Radio(a.listFilter == listFilterStarred && a.starTypeFilter < 0).Chosen() {
					a.listFilter = listFilterStarred
					a.starTypeFilter = -1
				}
			} else {
				if m.Item(a.t("filter.pages")).Radio(a.listFilter == listFilterPages).Chosen() {
					a.listFilter = listFilterPages
					a.starTypeFilter = -1
				}
				if m.Item(a.t("filter.nav")).Radio(a.listFilter == listFilterNav).Chosen() {
					a.listFilter = listFilterNav
					a.starTypeFilter = -1
				}
				m.Separator()
				if m.Item(a.t("filter.pinned")).Radio(a.listFilter == listFilterPinned).Chosen() {
					a.listFilter = listFilterPinned
					a.starTypeFilter = -1
				}
				if m.Item(a.t("filter.starred")).Radio(a.listFilter == listFilterStarred && a.starTypeFilter < 0).Chosen() {
					a.listFilter = listFilterStarred
					a.starTypeFilter = -1
				}
			}
			m.Submenu(a.t("star.byType"), func(sm *ui.Menu) {
				if sm.Item(a.t("star.all")).Radio(a.listFilter == listFilterStarred && a.starTypeFilter < 0).Chosen() {
					a.listFilter = listFilterStarred
					a.starTypeFilter = -1
				}
				sm.Separator()
				for _, opt := range allStarTypes {
					if sm.Item(a.t(opt.key)).Radio(a.listFilter == listFilterStarred && a.starTypeFilter == opt.id).Chosen() {
						a.listFilter = listFilterStarred
						a.starTypeFilter = opt.id
					}
				}
			})
			m.Separator()
			searchLabel := a.t("filter.showSearch")
			if a.listSearchOpen {
				searchLabel = a.t("filter.hideSearch")
			}
			if m.Item(searchLabel).Shortcut(ui.Ctrl, ui.KeyF).Chosen() {
				a.listSearchOpen = !a.listSearchOpen
				if !a.listSearchOpen {
					a.postSearchQuery = ""
					a.subSearchQuery = ""
				}
			}
		})
	})
	hairlineH(c, pal)
}

func toolbarLabeledBtn(c *ui.Context, key string, icon *ui.SVG, label, tip string, pal macPalette) ui.Element {
	if tip == "" {
		tip = label
	}
	btn := ui.ButtonBase(c.Key(key)).Label(label).Height(26).Padding(0, 8, 0, 7).Radius(6).
		Center().Cursor(ui.CursorPointer).Tooltip(tip).Transition(rowHoverTransition)
	fg := pal.secondary
	if btn.Pressed() {
		btn.Background(pal.active)
		fg = pal.ink
	} else if btn.Hovered() || btn.FocusVisible() {
		btn.Background(pal.hover)
		fg = pal.ink
	}
	btn.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(13.5, 13.5).TextColor(fg).Shrink(0)
			}
			ui.Text(c, label).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(fg).NoWrap()
		})
	})
	return btn
}

// viewDetailToolbar renders the 44px top bar integrated into Column 3
// (ArticleView / Editor / Dashboard), matching macOS ArticleView.toolbar.
func (a *App) viewDetailToolbar(c *ui.Context, showBottomBorder bool) {
	pal := a.pal
	h := a.topBarHeight(c)
	rightPad := a.topBarRightPad(c)
	leftPad := float32(10)
	if a.sidebarCollapsed && (a.mode == viewOverview || a.postsCollapsed) {
		leftPad = a.topBarLeftPad(c)
	}

	stickyTitle, readProgress := a.activeReadingProgress()
	ui.Row(c).Height(h).Shrink(0).AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).
		Background(pal.canvas).Padding(0, rightPad, 0, leftPad).DragWindow().Children(func() {
		// Leading group: macOS toolbarPlanetView (always accessible in site/subscription mode).
		ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
			if a.sidebarCollapsed && (a.mode == viewOverview || a.postsCollapsed) {
				if toolbarIconBtn(c, "tb-expand-sidebar", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).Clicked() {
					a.sidebarCollapsed = false
				}
			}
			if a.mode != viewOverview {
				if toolbarIconBtn(c, "tb-toggle-posts", lucide.PanelLeft(), a.t("nav.togglePosts")).Clicked() {
					a.postsCollapsed = !a.postsCollapsed
				}
			}
			a.viewPublishHistoryButton(c, "tb-publish-tasks")
			if a.mode == viewSite {
				if site := a.currentSite(); site != nil {
					siteID := site.ID
					ui.Box(c).Width(1).Height(16).MarginX(4).Background(pal.line)
					if toolbarLabeledBtn(c, "site-new-post", lucide.SquarePen(), a.t("toolbar.writePost"), a.t("toolbar.writePost"), pal).Clicked() {
						a.guardUnsaved(func() { a.startNewDraft(siteID) })
					}
					if toolbarLabeledBtn(c, "tb-quick-post", lucide.MessageSquarePlus(), a.t("toolbar.quickPost"), a.t("toolbar.quickPost"), pal).Clicked() {
						a.openQuickPostForSite(siteID)
					}
					if toolbarLabeledBtn(c, "site-settings", lucide.Settings2(), a.t("toolbar.siteSettings"), a.t("toolbar.siteSettings"), pal).Clicked() {
						a.openSiteSettings(*site)
					}
					if !a.editing {
						label := a.t("toolbar.publishSite")
						active, queued, stageLabel := a.sitePublishStatus(siteID)
						pending := active || queued
						if pending && stageLabel != "" {
							label = stageLabel
						}
						if pending {
							shortLabel := a.t("publish.badge.publishing")
							if queued && !active {
								shortLabel = a.t("publish.badge.queued")
							}
							ui.ButtonBase(c.Key("site-publish")).Label(label).
								Height(26).Padding(0, 8, 0, 7).Radius(6).Center().Tooltip(label).Disabled(true).
								Children(func() {
									ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
										spinningLoaderIcon(c, "site-publish-spin", 13.5, pal.accent)
										ui.Text(c, shortLabel).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.accent).NoWrap()
									})
								})
						} else if toolbarLabeledBtn(c, "site-publish", lucide.Upload(), label, label, pal).Clicked() {
							a.triggerPublishSite(*site)
						}
					}
				}
			}
			if a.mode == viewSubscription {
				if sub := a.currentSubscription(); sub != nil {
					subURL := sub.URL
					ui.Box(c).Width(1).Height(16).MarginX(4).Background(pal.line)
					if toolbarIconBtn(c, "sub-refresh", lucide.RefreshCw(), a.t("toolbar.refreshSub")).Clicked() {
						a.refreshSubscription(subURL)
					}
					toolbarIconBtn(c, "sub-more", lucide.Info(), a.t("toolbar.subActions")).Menu(func(m *ui.Menu) {
						if m.Item(a.t("menu.subMarkAllRead")).Chosen() {
							if err := a.backend.MarkSubscriptionRead(subURL); err != nil {
								a.setError(a.tf("status.markReadErr", err.Error()))
							} else {
								a.Reload()
								a.setStatus(a.t("status.markedAllRead"))
							}
						}
						if m.Item(a.t("menu.subEdit")).Chosen() {
							a.editSubOldURL = sub.URL
							a.editSubNewURL = sub.URL
							a.editSubTitle = sub.CustomTitle
							a.editSubErr = ""
							a.editSubOpen = true
						}
						m.Separator()
						if m.Item(a.t("menu.subUnfollow")).Danger().Chosen() {
							a.unfollowURL = sub.URL
							a.unfollowTitle = subscriptionTitle(*sub)
							a.unfollowOpen = true
						}
					})
				}
			}
		})

		// Flexible draggable middle area with global publish status capsule (while
		// publishing), TTS marquee (while speaking), sticky article title (when
		// scrolled), or subtle context title.
		ui.Row(c).Grow(1).MinWidth(12).Height(h).AlignItems(ui.Center).Justify(ui.Center).Gap(8).PaddingX(4).Clip().DragWindow().Children(func() {
			if a.viewPublishStatusPill(c) {
				if a.speaker != nil && a.speaker.Speaking() {
					if speakingTitle := a.activeSpeakingTitle(); speakingTitle != "" {
						a.viewTTSMarqueePill(c, speakingTitle)
					}
				} else if a.ttsTitle != "" {
					a.ttsTitle = ""
				}
				return
			}
			if a.speaker != nil && a.speaker.Speaking() {
				if speakingTitle := a.activeSpeakingTitle(); speakingTitle != "" {
					a.viewTTSMarqueePill(c, speakingTitle)
					return
				}
			} else if a.ttsTitle != "" {
				a.ttsTitle = ""
			}
			if stickyTitle != "" {
				ui.Text(c.Key("tb-sticky-title"), stickyTitle).Font(macPlanetFont).FontSize(13).FontWeight(600).
					TextColor(pal.ink).MaxLines(1).Ellipsis("…").
					Transition(stickyTitleTransition)
				return
			}
			ctxTitle := ""
			if a.mode == viewSite {
				if site := a.currentSite(); site != nil {
					ctxTitle = a.fallbackTitle(site.Name)
				}
			} else if cur, ok := a.currentSubItem(); ok {
				ctxTitle = cur.subTitle
			}
			if ctxTitle != "" {
				ui.Text(c.Key("tb-ctx-title"), ctxTitle).Font(macPlanetFont).FontSize(13).FontWeight(500).
					TextColor(pal.secondary).MaxLines(1).Ellipsis("…")
			}
		})

		// Trailing group: document/mode actions + global search & share.
		ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
			a.viewDetailToolbarActions(c)
			if a.mode != viewOverview {
				ui.Box(c).Width(1).Height(16).MarginX(2).Background(pal.line)
				if toolbarIconBtn(c, "tb-search", lucide.Search(), a.t("toolbar.searchPosts")).Clicked() {
					a.openGlobalSearch()
				}
			}
		})
	})

	if showBottomBorder {
		if readProgress > 0 {
			ui.Box(c).Height(1.5).AlignSelf(ui.Stretch).Background(pal.line).Children(func() {
				ui.Row(c).Fill().Children(func() {
					ui.Box(c).Grow(readProgress).Height(1.5).Background(pal.ink.Alpha(0.58))
					if rem := 1 - readProgress; rem > 0.001 {
						ui.Box(c).Grow(rem).Height(1.5)
					}
				})
			})
		} else {
			hairlineH(c, pal)
		}
	}
}

var stickyTitleTransition = ui.ElementTransition{
	Duration:     180 * time.Millisecond,
	ExitDuration: 140 * time.Millisecond,
	Enter:        &ui.Motion{Opacity: 0, Y: 5},
	Exit:         &ui.Motion{Opacity: 0, Y: -4},
}

func (a *App) activeReadingProgress() (stickyTitle string, progress float32) {
	const stickyThreshold float32 = 72
	if a.mode == viewSite && !a.editing {
		art := a.currentArticle()
		if art == nil {
			return "", 0
		}
		if a.readerScroll.Y > stickyThreshold {
			stickyTitle = a.fallbackTitle(art.Title)
		}
		if a.readerScroll.MaxY > 0 && a.readerScroll.Y > 0 {
			progress = a.readerScroll.Y / a.readerScroll.MaxY
		}
	} else if (a.mode == viewToday || a.mode == viewUnread || a.mode == viewStarred || a.mode == viewSubscription) && !a.subShowWebView {
		cur, ok := a.currentSubItem()
		if !ok {
			return "", 0
		}
		if a.subReaderScroll.Y > stickyThreshold {
			stickyTitle = a.fallbackTitle(cur.item.Title)
		}
		if a.subReaderScroll.MaxY > 0 && a.subReaderScroll.Y > 0 {
			progress = a.subReaderScroll.Y / a.subReaderScroll.MaxY
		}
	}
	if progress < 0 {
		progress = 0
	} else if progress > 1 {
		progress = 1
	}
	return stickyTitle, progress
}

func (a *App) activeSpeakingTitle() string {
	if a.mode == viewSite && !a.editing {
		if art := a.currentArticle(); art != nil {
			return a.fallbackTitle(art.Title)
		}
	}
	if cur, ok := a.currentSubItem(); ok {
		return a.fallbackTitle(cur.item.Title)
	}
	return ""
}

func spinningLoaderIcon(c *ui.Context, key string, size float32, color ui.Color) ui.Element {
	icon := ui.Icon(c.Key(key), lucide.LoaderCircle()).Size(size, size).TextColor(color).Shrink(0)
	if !c.Preferences().ReduceMotion {
		angle := icon.Loop("spin", 900*time.Millisecond, ui.Linear) * 360
		icon.Rotate(angle)
	}
	return icon
}

// viewWaveText renders a restrained per-character traveling wave for ongoing
// status text, automatically degrading to static text when Reduce Motion is on.
func viewWaveText(c *ui.Context, host ui.Element, text string, pal macPalette) {
	if c.Preferences().ReduceMotion {
		ui.Text(c, text).Font(macPlanetFont).FontSize(12).FontWeight(500).
			TextColor(pal.secondary).MaxWidth(180).MaxLines(1).Ellipsis("…")
		return
	}
	progress := float64(host.Loop("publish-wave", 2000*time.Millisecond, ui.Linear))
	runes := []rune(text)
	const (
		stagger = 0.045
		window  = 0.26
		liftPx  = 2.2
	)
	ui.Row(c).AlignItems(ui.Center).PaddingY(3).MaxWidth(180).Children(func() {
		for i, r := range runes {
			if r == ' ' {
				ui.Box(c).Width(3.5).Shrink(0)
				continue
			}
			phase := math.Mod(progress-float64(i)*stagger+4.0, 1.0)
			dy := float32(0)
			alpha := float32(0.80)
			if phase < window {
				wave := math.Sin((phase / window) * math.Pi)
				dy = float32(-liftPx * wave)
				alpha = float32(0.80 + 0.20*wave)
			}
			ch := ui.Text(c, string(r)).Font(macPlanetFont).FontSize(12).FontWeight(500).
				TextColor(pal.secondary).NoWrap().Shrink(0)
			if dy != 0 {
				ch.Translate(0, dy)
			}
			ch.Opacity(alpha)
		}
	})
}

// viewPublishStatusPill renders a global, non-blocking top-toolbar capsule while
// any site is publishing asynchronously, showing the site name, live stage with
// a restrained character-wave motion, and queued count across every view.
func (a *App) viewPublishStatusPill(c *ui.Context) bool {
	siteID, siteName, stageLabel, queued, active := a.activePublishSummary()
	if !active {
		return false
	}
	pal := a.pal
	tip := a.tf("publish.pill.tooltip", siteName, stageLabel)
	pillBg := pal.pillBg
	pillBorder := pal.accent.Alpha(0.32)

	pill := ui.ButtonBase(c.Key("tb-publish-status")).Label(tip).
		Height(26).Padding(0, 10, 0, 10).Radius(13).
		Background(pillBg).Border(0.5, pillBorder).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip(tip).
		Transition(stickyTitleTransition)
	switch {
	case pill.Pressed():
		pill.Background(pal.active)
	case pill.Hovered() || pill.FocusVisible():
		pill.Background(pal.hover)
		pill.Border(0.5, pal.accent.Alpha(0.55))
	}
	pill.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(pal.accent).Shrink(0)
			if !(a.mode == viewSite && a.selectedSiteID == siteID) {
				ui.Text(c, siteName).Font(macPlanetFont).FontSize(12).FontWeight(600).
					TextColor(pal.ink).MaxWidth(120).MaxLines(1).Ellipsis("…")
				ui.Text(c, "·").Font(macPlanetFont).FontSize(12).TextColor(pal.muted).NoWrap().Shrink(0)
			}
			viewWaveText(c, pill, stageLabel, pal)
			if queued > 0 {
				ui.Box(c).PaddingX(5).PaddingY(1).Radius(8).Background(pal.accent.Alpha(0.14)).Center().Shrink(0).Children(func() {
					ui.Text(c, a.tf("publish.pill.queued", queued)).Font(macPlanetFont).FontSize(10.5).FontWeight(600).
						TextColor(pal.accent).NoWrap()
				})
			}
		})
	})
	if pill.Clicked() {
		targetID := siteID
		a.guardUnsaved(func() { a.selectSite(targetID) })
	}
	return true
}

// viewTTSMarqueePill renders a compact, restrained speaking indicator whose
// title plays a single eased scroll pass when it exceeds the pill viewport,
// then rests at the start. Under Reduced Motion, the title remains static and
// ellipsized with the full title available in the tooltip.
func (a *App) viewTTSMarqueePill(c *ui.Context, title string) {
	pal := a.pal
	if a.ttsTitle != title {
		a.ttsTitle = title
		a.ttsRun++
	}
	const (
		viewportW = float32(180)
		speedPx   = float32(32)
	)
	textW, _ := c.MeasureText(0, ui.Span{Text: title, Font: macPlanetFont, Size: 12, Weight: 500})
	overflow := textW - viewportW
	reduceMotion := c.Preferences().ReduceMotion
	tip := title + " · " + a.t("toolbar.stopSpeak")

	pill := ui.ButtonBase(c.Key("tb-tts-marquee")).Label(a.t("toolbar.stopSpeak")).
		Height(24).Padding(0, 10, 0, 8).Radius(12).
		Background(pal.pillBg).Border(0.5, pal.prefsCardBorder).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip(tip).
		Transition(motionMicroTransition)
	switch {
	case pill.Pressed():
		pill.Background(pal.active)
	case pill.Hovered():
		pill.Background(pal.hover)
	}

	offsetX := float32(0)
	scrollActive := overflow > 0 && !reduceMotion
	if scrollActive {
		scrollDur := time.Duration(float64(overflow) / float64(speedPx) * float64(time.Second))
		if scrollDur < 1400*time.Millisecond {
			scrollDur = 1400 * time.Millisecond
		} else if scrollDur > 4000*time.Millisecond {
			scrollDur = 4000 * time.Millisecond
		}
		const (
			leadPause = 1000 * time.Millisecond
			tailPause = 1000 * time.Millisecond
			returnDur = 420 * time.Millisecond
		)
		tl := pill.Timeline("tts-marquee", ui.TimelineOptions{Run: a.ttsRun})
		offsetX = tl.Tween(ui.Tween{From: 0, To: -overflow, Duration: scrollDur, Ease: ui.EaseOut}, ui.AtTime(leadPause))
		offsetX += tl.Tween(ui.Tween{From: 0, To: overflow, Duration: returnDur, Ease: ui.EaseOut}, ui.AtTime(leadPause+scrollDur+tailPause))
	}

	pill.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, lucide.Volume2()).Size(12.5, 12.5).TextColor(pal.ink).Shrink(0)
			if scrollActive {
				ui.Box(c).Width(viewportW).Height(16).Clip().Children(func() {
					ui.Row(c).AlignItems(ui.Center).Translate(offsetX, 0).Children(func() {
						ui.Text(c, title).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.ink).NoWrap()
					})
				})
			} else {
				ui.Box(c).MaxWidth(viewportW).Height(16).AlignItems(ui.Center).Children(func() {
					ui.Text(c, title).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.ink).MaxLines(1).Ellipsis("…")
				})
			}
		})
	})
	if pill.Clicked() {
		a.toggleSpeak("", "")
	}
}

func (a *App) viewDetailToolbarActions(c *ui.Context) {
	pal := a.pal

	if a.mode == viewSite {
		if a.editing {
			if a.isEditorDirty() {
				ui.Box(c).Padding(2, 7, 2, 7).Radius(10).Background(pal.amber.Alpha(0.12)).Border(0.5, pal.amber.Alpha(0.32)).Children(func() {
					ui.Text(c, a.t("toolbar.unsaved")).Font(macPlanetFont).FontSize(11).FontWeight(500).TextColor(pal.amber).NoWrap()
				})
			}
			if toolbarLabeledBtn(c, "editor-save", lucide.Save(), a.t("toolbar.saveDraft"), a.t("toolbar.saveDraft"), pal).Clicked() {
				a.saveCurrentDraft()
			}
			if a.activeDraftID != "" {
				if toolbarIconBtn(c, "editor-delete", lucide.Trash2(), a.t("toolbar.deleteDraft")).Clicked() {
					a.deleteCurrentDraft()
				}
			}
			if job, ok := a.isCurrentArticlePublishInFlight(); ok {
				stage := a.publishJobLabel(job)
				btn := ui.ButtonBase(c.Key("editor-publish-inflight")).Label(stage).
					Height(26).Padding(0, 10, 0, 8).Radius(6).Center().
					Background(pal.accent.Alpha(0.12)).Border(0.5, pal.accent.Alpha(0.32)).
					Cursor(ui.CursorPointer).Tooltip(a.tf("status.articleAlreadyPublishing", stage)).
					Transition(rowHoverTransition)
				if btn.Hovered() || btn.FocusVisible() {
					btn.Background(pal.accent.Alpha(0.18))
				}
				btn.Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
						spinningLoaderIcon(c, "editor-publish-spin", 13, pal.accent)
						ui.Text(c, stage).Font(macPlanetFont).FontSize(12).FontWeight(500).TextColor(pal.accent).NoWrap()
					})
				})
				if btn.Clicked() {
					a.publicationHistory = publishHistoryState{open: true, taskID: job.Task.TaskID}
				}
				return
			}
			publishLabel := a.t("common.publish")
			if a.publishInProgress(a.selectedSiteID) {
				publishLabel = a.t("toolbar.queuePublish")
			}
			if macPrimaryButtonSmall(c, "editor-publish", publishLabel, pal) {
				a.publishCurrentDraft()
			}
			return
		}

		if art := a.currentArticle(); art != nil {
			if toolbarIconBtn(c, "reader-edit", lucide.PencilLine(), a.t("toolbar.editArticle")).Clicked() {
				a.openArticleForEdit(*art)
			}

			// Compact segmented icon pair for local & remote browser preview.
			ui.Row(c.Key("reader-open-pair")).Height(28).Radius(6).Padding(1).
				Background(pal.pillBg).Border(0.5, pal.prefsCardBorder).
				AlignItems(ui.Center).Clip().Shrink(0).Children(func() {
				pairBtn := func(key string, icon *ui.SVG, tip string) ui.Element {
					btn := ui.ButtonBase(c.Key(key)).Label(tip).Size(26, 25).Radius(4.5).
						Center().Cursor(ui.CursorPointer).Tooltip(tip).Transition(rowHoverTransition)
					fg := pal.secondary
					if btn.Pressed() {
						btn.Background(pal.active)
						fg = pal.ink
					} else if btn.Hovered() {
						btn.Background(pal.hover)
						fg = pal.ink
					}
					btn.Children(func() {
						ui.Icon(c, icon).Size(14, 14).TextColor(fg)
					})
					return btn
				}
				if pairBtn("reader-open-local", lucide.Monitor(), a.t("toolbar.openLocal")).Clicked() {
					if site := a.currentSite(); site != nil {
						if u := articleLocalGatewayURL(a.resolvedLocalGateway(), *site, *art); u != "" {
							a.openSiteURL(c, u)
						} else {
							a.setError(a.t("status.articleLocalUnavailable"))
						}
					}
				}
				ui.Box(c).Width(0.5).Height(12).Background(pal.prefsCardBorder)
				if pairBtn("reader-open-remote", lucide.Globe(), a.t("toolbar.openRemote")).Clicked() {
					if site := a.currentSite(); site != nil {
						base := publicgateway.SiteURL(a.PublicGateway(), *site)
						if u := publicgateway.ArticleURL(base, *art); u != "" {
							a.openSiteURL(c, u)
						} else {
							a.setError(a.t("status.articleRemoteUnavailable"))
						}
					}
				}
			})
			speakLabel := a.t("toolbar.speak")
			if a.speaker != nil && a.speaker.Speaking() {
				speakLabel = a.t("toolbar.stopSpeak")
			}
			pinLabel := a.t("toolbar.pin")
			if art.Pinned != nil {
				pinLabel = a.t("toolbar.unpin")
			}
			toolbarIconBtn(c, "reader-more", lucide.Ellipsis(), a.t("toolbar.moreArticleActions")).Menu(func(m *ui.Menu) {
				if m.Item(pinLabel).Chosen() {
					a.toggleArticlePinned(*art)
				}
				if m.Item(a.t("toolbar.articleSettings")).Chosen() {
					a.openArticleSettings(*art)
				}
				if m.Item(a.t("toolbar.relatedArticles")).Chosen() {
					a.openRelatedArticles(art.SiteID, art.ID, "", "", art.Title)
				}
				if m.Item(speakLabel).Chosen() {
					a.toggleSpeak(art.Title, art.Content)
				}
				m.Separator()
				if m.Item(a.t("menu.artDelete")).Chosen() {
					a.deleteArticleID = art.ID
					a.deleteArticleTitle = art.Title
					a.deleteArticleOpen = true
				}
			})
		}
		return
	}

	if a.mode == viewToday || a.mode == viewUnread || a.mode == viewStarred || a.mode == viewSubscription {
		if cur, ok := a.currentSubItem(); ok {
			subURL, key := cur.subURL, cur.effective
			starIcon := lucide.Star()
			starColor := pal.secondary
			starLabel := a.t("toolbar.star")
			if cur.item.Starred {
				starIcon = iconStarSolid
				starColor = pal.yellow
				starLabel = a.t("toolbar.unstar")
			}
			if toolbarIconBtnColored(c, "sub-star", starIcon, starColor, starLabel, pal).Clicked() {
				if err := a.backend.StarSubscription(subURL, key, !cur.item.Starred); err != nil {
					a.setError(a.tf("status.starErr", err.Error()))
				} else {
					a.Reload()
				}
			}

			readLabel := a.t("menu.subMarkUnread")
			readColor := pal.secondary
			if !cur.item.Read {
				readLabel = a.t("menu.subMarkRead")
				readColor = pal.accent
			}
			if toolbarIconBtnColored(c, "sub-toggle-read", lucide.CircleDot(), readColor, readLabel, pal).Clicked() {
				if err := a.backend.SetSubscriptionRead(subURL, key, !cur.item.Read); err != nil {
					a.setError(a.tf("status.readStateErr", err.Error()))
				} else {
					a.Reload()
				}
			}

			body := cur.item.Content
			if body == "" {
				body = cur.item.Description
			}
			mdBody := htmlToReadableMarkdown(body)
			speakIcon := lucide.Volume2()
			speakLabel := a.t("toolbar.speak")
			if a.speaker != nil && a.speaker.Speaking() {
				speakIcon = lucide.VolumeX()
				speakLabel = a.t("toolbar.stopSpeak")
			}
			if toolbarIconBtn(c, "sub-speak", speakIcon, speakLabel).Clicked() {
				a.toggleSpeak(cur.item.Title, mdBody)
			}

			if toolbarIconBtn(c, "sub-related", lucide.FileText(), a.t("toolbar.relatedArticles")).Clicked() {
				a.openRelatedArticles("", "", subURL, key, cur.item.Title)
			}

			if link := strings.TrimSpace(cur.item.Link); link != "" {
				webIcon := lucide.Globe()
				webLabel := a.t("toolbar.viewOriginalWeb")
				webColor := pal.secondary
				if a.subShowWebView {
					webIcon = lucide.FileText()
					webLabel = a.t("toolbar.switchReaderMode")
					webColor = pal.accent
				}
				if toolbarIconBtnColored(c, "sub-toggle-web", webIcon, webColor, webLabel, pal).Clicked() {
					if a.newWebView != nil {
						a.subShowWebView = !a.subShowWebView
						if !a.subShowWebView {
							a.destroySubWebView()
						}
					} else if a.openExternal != nil {
						if err := a.openExternal(link); err != nil {
							a.setError(a.tf("status.openWebErr", err.Error()))
						}
					}
				}
			}
		}
		return
	}

	// Overview (Dashboard) mode actions: clean macOS icon buttons matching detail toolbar.
	if toolbarIconBtn(c, "tb-search", lucide.Search(), a.t("toolbar.searchPosts")).Clicked() {
		a.openGlobalSearch()
	}
	if toolbarIconBtn(c, "dash-compose", lucide.SquarePen(), a.t("toolbar.writePost")).Clicked() {
		a.handleDashboardCompose()
	}
}
