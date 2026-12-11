package nativeui

import (
	"errors"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

const publishTasksPluginID = "kinpage.publish-tasks"

// nativePlugin contributes a trusted, bundled surface to the native shell.
type nativePlugin struct {
	id, title, description  string
	quickTitle, writerTitle string
	required                bool
	icon                    func() *ui.SVG
	open, quick, stop       func()
	workspace, dialogs      func(*ui.Context)
	modalOpen               func() bool
}

func (a *App) registerPublishTasksPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: publishTasksPluginID, title: "publish.tasks", description: "plugins.publishTasksDesc",
		required: true, icon: lucide.ListTodo,
		open: func() {
			a.publicationHistory = publishHistoryState{open: true}
			a.MarkPublicationJobsDirty()
			a.refreshPublicationJobs()
		},
		dialogs:   a.viewPublishHistory,
		modalOpen: func() bool { return a.publicationHistory.open },
	})
}

func (a *App) pluginByID(id string) (nativePlugin, bool) {
	for _, plugin := range a.plugins {
		if plugin.id == id {
			return plugin, true
		}
	}
	return nativePlugin{}, false
}

func (a *App) pluginEnabled(plugin nativePlugin) bool {
	return plugin.required || !slices.Contains(a.disabledPlugins, plugin.id)
}

func (a *App) setPluginEnabled(id string, enabled bool) error {
	plugin, ok := a.pluginByID(id)
	if !ok || plugin.required && !enabled {
		return errors.New("plugin cannot be changed")
	}
	if enabled == a.pluginEnabled(plugin) {
		return nil
	}

	previous := a.disabledPlugins
	if enabled {
		a.disabledPlugins = slices.DeleteFunc(slices.Clone(previous), func(value string) bool { return value == id })
	} else {
		a.disabledPlugins = append(slices.Clone(previous), id)
	}
	if err := a.maybeSaveLayoutPrefs(); err != nil {
		a.disabledPlugins = previous
		return err
	}
	if !enabled {
		if plugin.stop != nil {
			plugin.stop()
		}
		if a.mode == viewPlugin && a.activePlugin == id {
			a.mode, a.activePlugin = viewOverview, ""
			a.clearStatus()
		}
	}
	return nil
}

func (a *App) openPublishTasksPlugin() {
	if plugin, ok := a.pluginByID(publishTasksPluginID); ok {
		a.openPlugin(plugin)
	}
}

func (a *App) openPlugin(plugin nativePlugin) {
	if !a.pluginEnabled(plugin) {
		return
	}
	if plugin.workspace == nil {
		plugin.open()
		return
	}
	a.guardUnsaved(func() {
		if !a.pluginEnabled(plugin) {
			return
		}
		a.mode, a.activePlugin = viewPlugin, plugin.id
		a.editing = false
		a.clearStatus()
		plugin.open()
	})
}

func (a *App) viewPluginWorkspace(c *ui.Context) {
	if plugin, ok := a.pluginByID(a.activePlugin); ok && a.pluginEnabled(plugin) && plugin.workspace != nil {
		plugin.workspace(c)
	}
}
