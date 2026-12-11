package nativeui

import "github.com/egoist/mygo/ui"

// nativePlugin contributes a trusted, bundled surface to the native shell.
type nativePlugin struct {
	id, title, quickTitle, writerTitle string
	icon                               func() *ui.SVG
	open, quick                        func()
	workspace, dialogs                 func(*ui.Context)
	modalOpen                          func() bool
}

func (a *App) openPlugin(plugin nativePlugin) {
	a.guardUnsaved(func() {
		a.mode, a.activePlugin = viewPlugin, plugin.id
		a.editing = false
		a.clearStatus()
		plugin.open()
	})
}

func (a *App) viewPluginWorkspace(c *ui.Context) {
	for _, plugin := range a.plugins {
		if plugin.id == a.activePlugin {
			plugin.workspace(c)
			return
		}
	}
}
