package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func (a *App) viewToolsPlugins(c *ui.Context) {
	pal, settings := a.pal, &a.toolsModal
	ui.Text(c, a.t("plugins.builtIn")).Font(macPlanetFont).FontSize(13).FontWeight(600).TextColor(pal.prefsInk)
	macHighlightCard(c, pal, settings.highlightID == "global-plugins", func() {
		for i, plugin := range a.plugins {
			if i > 0 {
				hairlineH(c.Key("plugin-divider-"+plugin.id), pal)
			}
			ui.Row(c.Key("plugin-row-" + plugin.id)).Gap(12).AlignItems(ui.Center).AlignSelf(ui.Stretch).Children(func() {
				ui.Icon(c, plugin.icon()).Size(20, 20).TextColor(pal.prefsSecondary)
				ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
					ui.Text(c, a.t(plugin.title)).Font(macPlanetFont).FontSize(15).FontWeight(600).TextColor(pal.prefsInk)
					ui.Text(c, a.t(plugin.description)).Font(macPlanetFont).FontSize(13).TextColor(pal.prefsMuted)
				})
				if plugin.required {
					ui.Row(c).Gap(5).Shrink(0).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, lucide.Lock()).Size(13, 13).TextColor(pal.prefsMuted)
						ui.Text(c, a.t("plugins.required")).Font(macPlanetFont).FontSize(13).TextColor(pal.prefsMuted).NoWrap()
					})
					return
				}
				enabled := a.pluginEnabled(plugin)
				next := enabled
				ui.Switch(c.Key("plugin-enabled-"+plugin.id), &next).Label(a.tf("plugins.toggle", a.t(plugin.title)))
				if next != enabled {
					settings.err = ""
					if err := a.setPluginEnabled(plugin.id, next); err != nil {
						settings.err = a.t("plugins.saveFailed")
					}
				}
			})
		}
	})
}
