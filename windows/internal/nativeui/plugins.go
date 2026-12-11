package nativeui

import (
	"errors"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

const publishTasksPluginID = "kinpage.publish-tasks"

type pluginRailPosition int

const (
	pluginRailHidden pluginRailPosition = iota
	pluginRailWorkspace
	pluginRailTools
)

// nativePlugin contributes a trusted, bundled surface to the native shell.
type nativePlugin struct {
	id, title, description     string
	required, enabledByDefault bool
	icon                       func() *ui.SVG
	rail                       pluginRailPosition
	open, stop                 func()
	configure                  func()
	workspace, dialogs         func(*ui.Context)
	modalOpen                  func() bool
	settings                   *nativePluginSettings
}

type nativePluginSettings struct {
	tab      int
	targetID string
	keywords []string
	view     func(*ui.Context)
	refresh  func()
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
	return plugin.required || !slices.Contains(a.disabledPlugins, plugin.id) &&
		(plugin.enabledByDefault || slices.Contains(a.enabledPlugins, plugin.id))
}

func (a *App) pluginEnabledByID(id string) bool {
	plugin, ok := a.pluginByID(id)
	return ok && a.pluginEnabled(plugin)
}

func (a *App) pluginForSettingsTab(tab int) (nativePlugin, bool) {
	for _, plugin := range a.plugins {
		if plugin.settings != nil && plugin.settings.tab == tab {
			return plugin, true
		}
	}
	return nativePlugin{}, false
}

func (a *App) setPluginEnabled(id string, enabled bool) error {
	plugin, ok := a.pluginByID(id)
	if !ok || plugin.required && !enabled {
		return errors.New("plugin cannot be changed")
	}
	if enabled == a.pluginEnabled(plugin) {
		return nil
	}

	previousEnabled, previousDisabled := a.enabledPlugins, a.disabledPlugins
	matchesID := func(value string) bool { return value == id }
	a.enabledPlugins = slices.DeleteFunc(slices.Clone(previousEnabled), matchesID)
	a.disabledPlugins = slices.DeleteFunc(slices.Clone(previousDisabled), matchesID)
	if enabled {
		a.enabledPlugins = append(a.enabledPlugins, id)
	} else {
		a.disabledPlugins = append(a.disabledPlugins, id)
	}
	if err := a.maybeSaveLayoutPrefs(); err != nil {
		a.enabledPlugins, a.disabledPlugins = previousEnabled, previousDisabled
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
		if plugin.settings != nil && a.toolsModal.open && a.toolsModal.tab == plugin.settings.tab {
			a.openToolsModal(toolsTabPlugins)
		}
	}
	return nil
}

func (a *App) openPlugin(id string) {
	plugin, ok := a.pluginByID(id)
	if !ok || !a.pluginEnabled(plugin) || plugin.open == nil {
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

func (a *App) openPluginConfiguration(plugin nativePlugin) {
	if !a.pluginEnabled(plugin) || plugin.configure == nil {
		return
	}
	if plugin.settings != nil {
		a.refreshToolsTab(plugin.settings.tab)
	}
	plugin.configure()
}

func (a *App) viewPluginWorkspace(c *ui.Context) {
	if plugin, ok := a.pluginByID(a.activePlugin); ok && a.pluginEnabled(plugin) && plugin.workspace != nil {
		plugin.workspace(c)
	}
}
