package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

const navRailWidth float32 = 48

// viewNavRail renders the fixed leftmost vertical icon rail (Activity Bar),
// keeping core workspace navigation, quick tools, IPFS node status, and Global
// Settings always one click away—even when the sidebar drawer is collapsed.
func (a *App) viewNavRail(c *ui.Context) {
	pal := a.pal
	railBg := pal.prefsSidebar
	if pal.dark {
		railBg = pal.prefsSidebar
	}

	railBtn := func(key string, icon *ui.SVG, label, tip string, active bool) ui.Element {
		if tip == "" {
			tip = label
		}
		btn := ui.ButtonBase(c.Key(key)).Label(label).
			Size(34, 34).Radius(8).Center().
			Cursor(ui.CursorPointer).Tooltip(tip).
			Transition(rowHoverTransition)
		fg := pal.secondary
		switch {
		case active:
			if pal.dark {
				btn.Background(ui.RGBA(255, 255, 255, 0.12))
			} else {
				btn.Background(ui.RGBA(15, 23, 42, 0.08))
			}
			fg = pal.ink
		case btn.Pressed():
			btn.Background(pal.active)
			fg = pal.ink
		case btn.Hovered() || btn.FocusVisible():
			btn.Background(pal.hover)
			fg = pal.ink
		}
		btn.Children(func() {
			ui.Icon(c, icon).Size(17, 17).TextColor(fg)
		})
		return btn
	}

	rail := ui.Column(c.Key("nav-rail")).Width(navRailWidth).Shrink(0).AlignSelf(ui.Stretch).
		Background(railBg).AlignItems(ui.Center).Padding(8, 0, 10, 0).Gap(6)
	rail.Children(func() {
		// Top primary navigation & quick tools.
		homeActive := a.mode == viewOverview && !a.toolsModal.open && !a.publicationHistory.open
		if railBtn("rail-home", lucide.House(), a.t("nav.overview"), a.t("nav.overview"), homeActive).Clicked() {
			a.guardUnsaved(func() {
				a.mode = viewOverview
				a.editing = false
				a.clearStatus()
				a.Reload()
			})
		}

		for _, plugin := range a.plugins {
			if plugin.workspace == nil || !a.pluginEnabled(plugin) {
				continue
			}
			title := a.t(plugin.title)
			if railBtn("rail-plugin-"+plugin.id, plugin.icon(), title, title,
				a.mode == viewPlugin && a.activePlugin == plugin.id).Clicked() {
				a.openPlugin(plugin)
			}
			if plugin.quick != nil {
				quickTitle := a.t(plugin.quickTitle)
				if railBtn("rail-plugin-quick-"+plugin.id, lucide.NotebookPen(), quickTitle, quickTitle, plugin.modalOpen != nil && plugin.modalOpen()).Clicked() {
					plugin.quick()
				}
			}
		}

		if railBtn("rail-write", lucide.SquarePen(), a.t("toolbar.writePost"), a.t("toolbar.writePost"), a.editing).Clicked() {
			if a.mode == viewSite && a.selectedSiteID != "" {
				siteID := a.selectedSiteID
				a.guardUnsaved(func() { a.startNewDraft(siteID) })
			} else {
				a.guardUnsaved(func() { a.handleDashboardCompose() })
			}
		}

		if railBtn("rail-quick-post", lucide.MessageSquarePlus(), a.t("toolbar.quickPost"), a.t("toolbar.quickPost"), a.quickPostOpen).Clicked() {
			if a.mode == viewSite && a.selectedSiteID != "" {
				a.openQuickPostForSite(a.selectedSiteID)
			} else {
				a.openQuickPost()
			}
		}

		if railBtn("rail-search", lucide.Search(), a.t("toolbar.searchPosts"), a.t("toolbar.searchPosts"), a.searchModalOpen).Clicked() {
			a.openGlobalSearch()
		}

		// Publish Tasks button with live accent dot when a publication is active.
		_, _, _, _, pubActive := a.activePublishSummary()
		pubBtn := ui.ButtonBase(c.Key("rail-publish-tasks")).Label(a.t("publish.tasks")).
			Size(34, 34).Radius(8).Center().
			Cursor(ui.CursorPointer).Tooltip(a.t("publish.tasks")).
			Transition(rowHoverTransition)
		pubFg := pal.secondary
		switch {
		case a.publicationHistory.open:
			if pal.dark {
				pubBtn.Background(ui.RGBA(255, 255, 255, 0.12))
			} else {
				pubBtn.Background(ui.RGBA(15, 23, 42, 0.08))
			}
			pubFg = pal.ink
		case pubBtn.Pressed():
			pubBtn.Background(pal.active)
			pubFg = pal.ink
		case pubBtn.Hovered() || pubBtn.FocusVisible():
			pubBtn.Background(pal.hover)
			pubFg = pal.ink
		}
		pubBtn.Children(func() {
			ui.Box(c).Size(20, 20).Center().Children(func() {
				ui.Icon(c, lucide.ListTodo()).Size(17, 17).TextColor(pubFg)
				if pubActive {
					ui.Box(c).Absolute().Top(0).Right(0).Size(6, 6).Radius(3).Background(pal.accent)
				}
			})
		})
		if pubBtn.Clicked() {
			a.openPublishTasksPlugin()
		}

		ui.Box(c).Width(20).Height(0.5).MarginY(2).Background(pal.line)

		aiActive := a.toolsModal.open && a.toolsModal.tab == toolsTabAI
		if railBtn("rail-ai", lucide.Sparkles(), a.t("nav.aiAssistant"), a.t("nav.aiAssistant"), aiActive).Clicked() {
			a.openToolsModal(toolsTabAI)
		}

		trashActive := a.toolsModal.open && a.toolsModal.tab == toolsTabTrash
		if railBtn("rail-trash", lucide.Trash2(), a.t("menu.trash"), a.t("menu.trash"), trashActive).Clicked() {
			a.openToolsModal(toolsTabTrash)
		}

		// Flexible draggable spacer separating top nav from bottom utilities.
		ui.Box(c).Grow(1).MinHeight(12).AlignSelf(ui.Stretch).DragWindow()

		// Bottom utility group: IPFS status popover + Global Settings.
		dotColor := pal.green
		ipfsLabel := a.t("ipfs.online")
		st := a.ipfsModal.status
		switch {
		case st.Disabled:
			dotColor = pal.muted
			ipfsLabel = a.t("ipfs.disabled")
		case st.Running && st.Online:
			dotColor = pal.green
			if st.Peers > 0 {
				ipfsLabel = a.tf("ipfs.onlinePeers", st.Peers)
			}
		case st.Running:
			dotColor = pal.amber
			ipfsLabel = a.t("ipfs.local")
		default:
			dotColor = pal.danger
			ipfsLabel = a.t("ipfs.offline")
		}

		ipfsBtn := ui.ButtonBase(c.Key("sys-ipfs")).Label(a.t("ipfs.node")).
			Size(34, 34).Radius(8).Center().
			Cursor(ui.CursorPointer).Tooltip(ipfsLabel + " · " + a.t("ipfs.viewStatus")).
			Transition(rowHoverTransition)
		ipfsFg := pal.secondary
		if a.ipfsModal.open {
			ipfsBtn.Background(pal.active)
			ipfsFg = pal.ink
		} else if ipfsBtn.Hovered() || ipfsBtn.FocusVisible() {
			ipfsBtn.Background(pal.hover)
			ipfsFg = pal.ink
		}
		ipfsBtn.Children(func() {
			ui.Box(c).Size(20, 20).Center().Children(func() {
				ui.Icon(c, lucide.Globe()).Size(17, 17).TextColor(ipfsFg)
				ui.Box(c).Absolute().Bottom(0).Right(0).Size(7, 7).Radius(3.5).
					Background(dotColor).Border(1.5, railBg)
			})
		})
		if ipfsBtn.Clicked() {
			a.settingsPopoverOpen = false
			a.ipfsModal.open = !a.ipfsModal.open
			if a.ipfsModal.open {
				a.refreshIPFSModal()
			}
		}

		settingsActive := a.settingsPopoverOpen || (a.toolsModal.open && a.toolsModal.tab != toolsTabAI && a.toolsModal.tab != toolsTabTrash)
		settingsBtn := railBtn("sidebar-open-settings", lucide.Settings(), a.t("nav.settings"), a.t("nav.appSettings"), settingsActive)
		if settingsBtn.Clicked() {
			a.ipfsModal.open = false
			a.settingsPopoverOpen = !a.settingsPopoverOpen
		}
	})
	ui.PopoverBase(c, rail, &a.ipfsModal.open, func(panel ui.Element) {
		panel.AttachTo(rail, ui.AnchorBottomLeft, ui.AnchorBottomRight).Margin(0, 0, 0, 1).
			Padding(6).Radius(10).Background(pal.prefsCard).Border(0.5, pal.prefsCardBorder).
			Shadow(0, 10, 28, 0, pal.shadowColor).
			Children(func() {
				a.viewIPFSPopoverContent(c)
			})
	})
	ui.PopoverBase(c, rail, &a.settingsPopoverOpen, func(panel ui.Element) {
		panel.AttachTo(rail, ui.AnchorBottomLeft, ui.AnchorBottomRight).Margin(0, 0, 0, 1).
			Padding(6).Radius(10).Background(pal.prefsCard).Border(0.5, pal.prefsCardBorder).
			Shadow(0, 10, 28, 0, pal.shadowColor).
			Children(func() {
				a.viewRailSettingsPopoverContent(c)
			})
	})
}

func (a *App) viewRailSettingsPopoverContent(c *ui.Context) {
	pal := a.pal
	popRow := func(key string, icon *ui.SVG, label, shortcut string, onClick func()) {
		row := interactiveRow(c, key, label, ui.Transparent, pal.hover, pal.active).
			MinHeight(30).Radius(6).Padding(4, 10, 4, 10).
			Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Grow(1).MinWidth(0).Children(func() {
					if icon != nil {
						ui.Icon(c, icon).Size(14, 14).TextColor(pal.secondary).Shrink(0)
					}
					ui.Text(c, label).Font(macPlanetFont).FontSize(12.5).TextColor(pal.ink).Grow(1).NoWrap()
					if shortcut != "" {
						ui.Text(c, shortcut).Font(macPlanetFont).FontSize(11).TextColor(pal.muted).NoWrap().Shrink(0)
					}
				})
			})
		if row.Clicked() {
			a.settingsPopoverOpen = false
			onClick()
		}
	}

	ui.Column(c).Width(200).Padding(2).Gap(4).Children(func() {
		// Common setting 1: Inline language switcher.
		ui.Column(c).Padding(4, 6, 4, 6).Gap(6).AlignSelf(ui.Stretch).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, lucide.Globe()).Size(13, 13).TextColor(pal.muted).Shrink(0)
				ui.Text(c, a.t("menu.language")).Font(macPlanetFont).FontSize(11.5).FontWeight(500).TextColor(pal.muted)
			})
			locales := SupportedLocales()
			trackBg := ui.RGBA(15, 23, 42, 0.055)
			pillBg := ui.Hex("#ffffff")
			pillShadow := ui.RGBA(15, 23, 42, 0.08)
			if pal.dark {
				trackBg = ui.RGBA(255, 255, 255, 0.06)
				pillBg = ui.RGBA(255, 255, 255, 0.14)
				pillShadow = ui.RGBA(0, 0, 0, 0.24)
			}
			ui.Row(c.Key("rail-locale-seg")).AlignSelf(ui.Stretch).Padding(2).Radius(7).
				Background(trackBg).Gap(2).AlignItems(ui.Center).Children(func() {
				for _, loc := range locales {
					label := LocaleDisplayName(loc)
					active := a.Locale() == loc
					fg := pal.prefsSecondary
					if active {
						fg = pal.prefsInk
					}
					btn := ui.ButtonBase(c.Key("rail-locale-"+string(loc))).Label(label).
						Grow(1).MinWidth(0).Height(24).Padding(0, 3, 0, 3).Radius(5).
						Center().Cursor(ui.CursorPointer).Transition(rowHoverTransition)
					if active {
						btn.Background(pillBg).Shadow(0, 1, 2, 0, pillShadow)
					} else if btn.Hovered() || btn.FocusVisible() {
						btn.Background(pal.hover)
					}
					btn.Children(func() {
						txt := ui.Text(c, label).Font(macPlanetFont).FontSize(11).TextColor(fg).NoWrap()
						if active {
							txt.FontWeight(600)
						}
					})
					if btn.Clicked() && !active {
						a.SetLocale(loc)
						a.setStatus(a.tf("status.languageSwitched", label))
					}
				}
			})
		})

		// Common setting 2: Prevent system sleep toggle.
		if a.backend != nil {
			preventSleep := a.backend.PreventSleep()
			prev := preventSleep
			ui.Box(c).Padding(4, 6, 4, 6).AlignSelf(ui.Stretch).Children(func() {
				ui.Checkbox(c.Key("rail-prevent-sleep"), &preventSleep, a.t("menu.preventSleep"))
			})
			if preventSleep != prev {
				if err := a.backend.SetPreventSleep(preventSleep); err != nil {
					a.setError(a.tf("status.preventSleepErr", err.Error()))
				} else if preventSleep {
					a.setStatus(a.t("status.preventSleepOn"))
				} else {
					a.setStatus(a.t("status.preventSleepOff"))
				}
			}
		}

		ui.Box(c).PaddingY(2).AlignSelf(ui.Stretch).Children(func() { hairlineH(c, pal) })

		popRow("rail-refresh-data", lucide.RefreshCw(), a.t("menu.refreshData"), "", func() {
			a.Reload()
			a.setStatus(a.t("status.dataRefreshed"))
		})
		popRow("rail-check-updates", lucide.Download(), a.t("update.check"), "", func() {
			a.openToolsModal(toolsTabGeneral)
		})

		ui.Box(c).PaddingY(2).AlignSelf(ui.Stretch).Children(func() { hairlineH(c, pal) })

		popRow("rail-more-settings", lucide.Settings(), a.t("menu.moreSettings"), "Ctrl+,", func() {
			a.openToolsModal(toolsTabGeneral)
		})
	})
}
