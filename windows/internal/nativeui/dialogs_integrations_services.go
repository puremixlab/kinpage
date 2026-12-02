package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/services"
)

func (a *App) viewPlausibleConfigSheet(c *ui.Context, pal macPalette, m *integrationsModalState) {
	if macSheet(c, &m.plausibleModalOpen, macSheetProps{
		Title:        a.t("int.srv.plausibleModal"),
		Width:        480,
		PrimaryText:  a.t("int.srv.savePlausible"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			ui.Row(c).Gap(12).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("int.srv.domain"), "", pal, func() { ui.TextInput(c.Key("srv-pl-dom"), &m.plausibleDomain).AlignSelf(ui.Stretch) })
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, "Script ID", "", pal, func() { ui.TextInput(c.Key("srv-pl-sid"), &m.plausibleScriptID).AlignSelf(ui.Stretch) })
				})
			})
			ui.Row(c).Gap(12).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, "API Key", "", pal, func() { ui.TextInput(c.Key("srv-pl-tok"), &m.plausibleToken).Password().AlignSelf(ui.Stretch) })
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("int.srv.server"), "", pal, func() {
						ui.TextInput(c.Key("srv-pl-srv"), &m.plausibleServer).Placeholder("https://plausible.io").AlignSelf(ui.Stretch)
					})
				})
			})
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		if err := a.backend.ConfigurePlausibleAt(m.siteID, strings.TrimSpace(m.plausibleDomain), strings.TrimSpace(m.plausibleToken), strings.TrimSpace(m.plausibleScriptID), strings.TrimSpace(m.plausibleServer)); err != nil {
			m.err = err.Error()
		} else {
			m.plausibleConfigured = true
			m.err = ""
			m.msg = a.t("int.srv.savedPlausible")
			m.plausibleModalOpen = false
		}
	}
}

func (a *App) viewFilebaseConfigSheet(c *ui.Context, pal macPalette, m *integrationsModalState) {
	if macSheet(c, &m.filebaseModalOpen, macSheetProps{
		Title:        a.t("int.srv.filebaseModal"),
		Width:        460,
		PrimaryText:  a.t("int.srv.saveFilebase"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			macField(c, a.t("int.srv.filebasePinName"), "", pal, func() { ui.TextInput(c.Key("srv-fb-name"), &m.filebaseBucket).AlignSelf(ui.Stretch) })
			macField(c, "Filebase Token", "", pal, func() { ui.TextInput(c.Key("srv-fb-tok"), &m.filebaseToken).Password().AlignSelf(ui.Stretch) })
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		if err := a.backend.ConfigureService(m.siteID, "filebase", strings.TrimSpace(m.filebaseBucket), strings.TrimSpace(m.filebaseToken)); err != nil {
			m.err = err.Error()
		} else {
			m.filebaseConfigured = true
			m.err = ""
			m.msg = a.t("int.srv.savedFilebase")
			m.filebaseModalOpen = false
		}
	}
}

func (a *App) kinpinStatusLabel(status string) (string, ui.Color) {
	pal := a.pal
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pending":
		return a.t("int.srv.kinpinStatus.pending"), pal.amber
	case "syncing":
		return a.t("int.srv.kinpinStatus.syncing"), pal.amber
	case "ready":
		return a.t("int.srv.kinpinStatus.ready"), pal.green
	case "degraded":
		return a.t("int.srv.kinpinStatus.degraded"), pal.amber
	case "error":
		return a.t("int.srv.kinpinStatus.error"), pal.danger
	default:
		return "", pal.green
	}
}

func (a *App) viewKinpinServiceCard(c *ui.Context, pal macPalette, m *integrationsModalState) {
	if !m.kinpinConfigured {
		if settingsEmptyState(c, "srv-kp-empty-add", lucide.Upload(), a.t("int.srv.kinpinEmpty"), a.t("common.add"), pal) {
			m.err = ""
			m.kinpinTestMsg = ""
			m.kinpinTestErr = ""
			m.kinpinModalOpen = true
		}
		return
	}
	dotColor := pal.green
	statusLabel := ""
	if m.kinpinStatus != nil {
		statusLabel, dotColor = a.kinpinStatusLabel(m.kinpinStatus.Status)
	}
	macInsetCard(c, pal, func() {
		ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
					ui.Box(c).Size(7, 7).Radius(4).Background(dotColor).Shrink(0)
					ui.Text(c, "Kinpin").Font(macPlanetFont).FontSize(13).FontWeight(600).TextColor(pal.prefsInk)
					if statusLabel != "" {
						ui.Box(c).Padding(1, 7, 1, 7).Radius(99).Background(dotColor.Alpha(0.14)).Children(func() {
							ui.Text(c, statusLabel).Font(macPlanetFont).FontSize(11).FontWeight(500).TextColor(dotColor).NoWrap()
						})
					}
				})
				meta := strings.TrimSpace(m.kinpinSlug)
				if srv := strings.TrimSpace(m.kinpinServer); srv != "" {
					if meta != "" {
						meta += " · " + srv
					} else {
						meta = srv
					}
				}
				if meta != "" {
					ui.Text(c, meta).Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted).MaxLines(1).Ellipsis("…")
				}
			})
			ui.Row(c).Gap(6).Shrink(0).Children(func() {
				if macSecondaryButton(c, "srv-kp-sync", a.t("int.srv.reqKinpinSync"), pal) {
					if st, err := a.backend.RequestKinpinSync(m.siteID); err != nil {
						m.err = err.Error()
					} else {
						stCopy := st
						m.kinpinStatus = &stCopy
						if st.URL != "" {
							m.kinpinLastURL = st.URL
						}
						m.err = ""
						m.msg = a.t("int.srv.reqKinpinDone")
					}
				}
				if macSecondaryButton(c, "srv-kp-status", a.t("int.srv.refreshKinpin"), pal) {
					if st, err := a.backend.KinpinStatus(m.siteID); err != nil {
						m.err = err.Error()
					} else {
						stCopy := st
						m.kinpinStatus = &stCopy
						if st.URL != "" {
							m.kinpinLastURL = st.URL
						}
						m.err = ""
					}
				}
				if macSecondaryButton(c, "srv-kp-edit", a.t("common.edit"), pal) {
					m.err = ""
					m.kinpinTestMsg = ""
					m.kinpinTestErr = ""
					m.kinpinModalOpen = true
				}
			})
		})

		if st := m.kinpinStatus; st != nil {
			prefsHairlineH(c, pal)
			ui.Column(c).Gap(6).AlignSelf(ui.Stretch).Children(func() {
				if st.URL != "" {
					if st.Current != nil {
						a.viewAddressRow(c, "srv-kp-url", a.t("int.srv.kinpinHostedURL"), st.URL, true, pal)
					} else {
						ui.Text(c, a.t("int.srv.kinpinWaitingFirst")).Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted)
					}
				}
				if st.Current != nil {
					if st.Current.URL != "" {
						a.viewAddressRow(c, "srv-kp-cur-url", a.t("int.srv.kinpinCurrentURL"), st.Current.URL, true, pal)
					}
					if site := a.findSiteByID(m.siteID); site != nil && site.LastPublishedCID != "" {
						if services.KinpinSiteMatchesCID(*st, site.LastPublishedCID) {
							ui.Text(c, a.t("int.srv.kinpinMatched")).Font(macPlanetFont).FontSize(11.5).TextColor(pal.green)
						} else {
							ui.Text(c, a.t("int.srv.kinpinPendingMatch")).Font(macPlanetFont).FontSize(11.5).TextColor(pal.amber)
						}
					}
				}
				if st.Observed != "" && (st.Current == nil || st.Observed != st.Current.Path) {
					ui.Text(c, a.tf("int.srv.kinpinObserved", st.Observed)).Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted).MaxLines(1).Ellipsis("…")
				}
				if st.LastError != "" {
					ui.Text(c, st.LastError).Font(macPlanetFont).FontSize(11.5).TextColor(pal.danger)
				}
				if len(st.Snapshots) > 1 {
					ui.Text(c, a.tf("int.srv.kinpinSnapshots", len(st.Snapshots))).Font(macPlanetFont).FontSize(11.5).FontWeight(500).TextColor(pal.prefsSecondary)
					start := len(st.Snapshots) - 3
					if start < 0 {
						start = 0
					}
					for i := len(st.Snapshots) - 1; i >= start; i-- {
						snap := st.Snapshots[i]
						label := snap.ID
						if snap.VerifiedAt != "" {
							label = snap.ID + " · " + snap.VerifiedAt
						}
						a.viewAddressRow(c, fmt.Sprintf("srv-kp-snap-%d", i), label, snap.URL, true, pal)
					}
				}
			})
		} else if m.kinpinLastURL != "" {
			prefsHairlineH(c, pal)
			ui.Text(c, m.kinpinLastURL).Font(macPlanetFont).FontSize(11.5).TextColor(pal.prefsMuted).MaxLines(1).Ellipsis("…")
		}
	})
}

func (a *App) viewKinpinConfigSheet(c *ui.Context, pal macPalette, m *integrationsModalState) {
	tokenPlaceholder := ""
	if m.kinpinConfigured {
		tokenPlaceholder = a.t("int.srv.kinpinTokenKeep")
	}
	if macSheet(c, &m.kinpinModalOpen, macSheetProps{
		Title:        a.t("int.srv.kinpinModal"),
		Width:        480,
		PrimaryText:  a.t("int.srv.saveKinpin"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			ui.Row(c).Gap(12).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("int.srv.kinpinServer"), "", pal, func() {
						ui.TextInput(c.Key("srv-kp-srv"), &m.kinpinServer).Placeholder(services.DefaultKinpinBaseURL).AutoFocus().AlignSelf(ui.Stretch)
					})
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("int.srv.kinpinSlug"), "", pal, func() {
						ui.TextInput(c.Key("srv-kp-slug"), &m.kinpinSlug).Placeholder("puremix").AlignSelf(ui.Stretch)
					})
				})
			})
			macField(c, a.t("int.srv.kinpinToken"), "", pal, func() {
				ui.TextInput(c.Key("srv-kp-tok"), &m.kinpinToken).Placeholder(tokenPlaceholder).Password().AlignSelf(ui.Stretch)
			})
			macField(c, a.t("int.srv.kinpinSource"), "", pal, func() {
				ui.TextInput(c.Key("srv-kp-src"), &m.kinpinSource).Placeholder(a.t("int.srv.kinpinSourceHint")).AlignSelf(ui.Stretch)
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).AlignSelf(ui.Stretch).Children(func() {
				if macSecondaryButton(c, "srv-kp-test", a.t("int.srv.testKinpin"), pal) {
					if err := a.backend.TestKinpinConnection(m.siteID, strings.TrimSpace(m.kinpinServer), strings.TrimSpace(m.kinpinToken)); err != nil {
						m.kinpinTestErr = err.Error()
						m.kinpinTestMsg = ""
					} else {
						m.kinpinTestErr = ""
						m.kinpinTestMsg = a.t("int.srv.testKinpinOk")
					}
				}
				if m.kinpinConfigured {
					if macSecondaryButton(c, "srv-kp-disable", a.t("int.srv.disableKinpin"), pal) {
						if err := a.backend.DisableKinpin(m.siteID); err != nil {
							m.err = err.Error()
						} else {
							m.kinpinConfigured = false
							m.kinpinToken = ""
							m.kinpinLastURL = ""
							m.kinpinStatus = nil
							m.kinpinTestMsg = ""
							m.kinpinTestErr = ""
							m.err = ""
							m.msg = a.t("int.srv.disabledKinpin")
							m.kinpinModalOpen = false
						}
					}
				}
			})
			if m.kinpinTestMsg != "" {
				ui.Text(c, m.kinpinTestMsg).Font(macPlanetFont).FontSize(12).TextColor(pal.green)
			}
			if m.kinpinTestErr != "" {
				ui.Text(c, m.kinpinTestErr).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
			}
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		server := strings.TrimSpace(m.kinpinServer)
		if server == "" {
			server = services.DefaultKinpinBaseURL
		}
		slug := strings.ToLower(strings.TrimSpace(m.kinpinSlug))
		source := strings.TrimSpace(m.kinpinSource)
		token := strings.TrimSpace(m.kinpinToken)
		if err := a.backend.ConfigureKinpin(m.siteID, server, slug, source, token); err != nil {
			m.err = err.Error()
		} else {
			m.kinpinServer = server
			m.kinpinSlug = slug
			m.kinpinSource = source
			m.kinpinToken = ""
			m.kinpinConfigured = true
			m.kinpinTestMsg = ""
			m.kinpinTestErr = ""
			m.err = ""
			m.msg = a.t("int.srv.savedKinpin")
			m.kinpinModalOpen = false
		}
	}
}

func (a *App) viewPinnableConfigSheet(c *ui.Context, pal macPalette, m *integrationsModalState) {
	if macSheet(c, &m.pinnableModalOpen, macSheetProps{
		Title:        a.t("int.srv.pinnableModal"),
		Width:        460,
		PrimaryText:  a.t("int.srv.savePinnable"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			macField(c, "Pinnable Endpoint", "", pal, func() { ui.TextInput(c.Key("srv-pin-ep"), &m.pinnableEndpoint).AlignSelf(ui.Stretch) })
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		if err := a.backend.ConfigurePinnable(m.siteID, strings.TrimSpace(m.pinnableEndpoint)); err != nil {
			m.err = err.Error()
		} else {
			m.pinnableConfigured = true
			m.err = ""
			m.msg = a.t("int.srv.savedPinnable")
			m.pinnableModalOpen = false
		}
	}
}

func (a *App) viewDWebServicesConfigSheet(c *ui.Context, pal macPalette, m *integrationsModalState) {
	if macSheet(c, &m.dwebModalOpen, macSheetProps{
		Title:        a.t("int.srv.dwebModal"),
		Width:        460,
		PrimaryText:  a.t("int.srv.saveDweb"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			macField(c, a.t("int.srv.domain"), "", pal, func() {
				ui.TextInput(c.Key("srv-dweb-dom"), &m.dwebDomain).Placeholder("example.eth").AlignSelf(ui.Stretch)
			})
			macField(c, "API Key", "", pal, func() {
				ui.TextInput(c.Key("srv-dweb-tok"), &m.dwebToken).Password().AlignSelf(ui.Stretch)
			})
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		if err := a.backend.ConfigureService(m.siteID, "dwebservices", strings.TrimSpace(m.dwebDomain), strings.TrimSpace(m.dwebToken)); err != nil {
			m.err = err.Error()
		} else {
			m.dwebConfigured = true
			m.err = ""
			m.msg = a.t("int.srv.savedDweb")
			m.dwebModalOpen = false
		}
	}
}
