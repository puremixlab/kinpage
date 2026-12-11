package nativeui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/services"
)

const tipCreatorPluginID = "kinpage.tip-creator"

func (a *App) registerTipCreatorPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: tipCreatorPluginID, title: "settings.tabTip", description: "settings.tip.desc",
		icon:      lucide.Heart,
		open:      func() { a.openTipModal("") },
		stop:      func() { a.tipModalOpen = false },
		dialogs:   a.viewTipCreatorSheet,
		modalOpen: func() bool { return a.tipModalOpen },
		settings: &nativePluginSettings{
			tab: toolsTabTip, targetID: "global-tip",
			keywords: []string{"tip", "donate", "eth", "打赏", "打賞", "创作者", "創作者", "赞助", "贊助"},
			view:     a.viewToolsTip,
		},
	})
}

func (a *App) viewToolsTip(c *ui.Context) {
	pal := a.pal
	if settingsEmptyState(c, "settings-tip-open", lucide.Heart(), a.t("settings.tip.desc"), a.t("settings.tip.openBtn"), pal) {
		a.openPlugin(tipCreatorPluginID)
	}
}

func (a *App) openTipModal(recipient string) {
	if !a.pluginEnabledByID(tipCreatorPluginID) {
		return
	}
	a.tipRecipient = strings.TrimSpace(recipient)
	if a.tipAmount == "" {
		a.tipAmount = "0.005"
	}
	a.tipErr = ""
	a.tipModalOpen = true
}

func (a *App) viewTipCreatorSheet(c *ui.Context) {
	pal := a.pal
	if macSheet(c, &a.tipModalOpen, macSheetProps{
		Title:        a.t("dialog.tip.title"),
		Width:        460,
		PrimaryText:  a.t("dialog.tip.primary"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			macField(c, a.t("dialog.tip.recipientField"), "", pal, func() {
				ui.TextInput(c.Key("tip-recipient"), &a.tipRecipient).Placeholder(a.t("dialog.tip.recipientPlaceholder")).Label(a.t("dialog.tip.recipientLabel")).AlignSelf(ui.Stretch)
			})
			macField(c, a.t("dialog.tip.amountField"), "", pal, func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).AlignSelf(ui.Stretch).Children(func() {
					ui.Box(c).Grow(1).MinWidth(0).Children(func() {
						ui.TextInput(c.Key("tip-amount"), &a.tipAmount).Placeholder("0.005").Label(a.t("dialog.tip.amountLabel")).AlignSelf(ui.Stretch)
					})
					for _, preset := range []string{"0.001", "0.005", "0.01"} {
						p := preset
						if macSecondaryButton(c, "tip-preset-"+p, p+" ETH", pal) {
							a.tipAmount = p
						}
					}
				})
			})
		})
		if uri, err := services.BuildTipPaymentURI(a.tipRecipient, a.tipAmount); err == nil {
			ui.Text(c, "EIP-681: "+uri).Font(macPlanetFont).FontSize(11).TextColor(pal.muted).MaxLines(2).Ellipsis("…")
		}
		if a.tipErr != "" {
			ui.Text(c, a.tipErr).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	}) {
		uri, err := services.BuildTipPaymentURI(a.tipRecipient, a.tipAmount)
		if err != nil {
			a.tipErr = err.Error()
			return
		}
		if a.openExternal != nil {
			if err := a.openExternal(uri); err != nil {
				a.tipErr = a.tf("status.tipOpenErr", err.Error())
				return
			}
		}
		a.tipModalOpen = false
		a.setStatus(a.tf("status.tipOpened", a.tipRecipient))
	}
}
