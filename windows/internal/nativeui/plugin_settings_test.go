package nativeui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/ideainbox"
	"windows/internal/services"
)

func TestNativeBuiltInPluginSettings(t *testing.T) {
	prefsPath := filepath.Join(t.TempDir(), "nativeui-layout.json")
	client := &testIdeaClient{entries: []ideainbox.Entry{{ID: "kept", Title: "已保存的写作灵感"}}}
	// A stale or manually edited preference cannot disable a required plugin.
	if err := writeLayoutPrefs(prefsPath, layoutPrefs{DisabledPlugins: []string{publishTasksPluginID}}); err != nil {
		t.Fatal(err)
	}
	openApp := func() (*App, *ui.Tester) {
		app := New(&fakeBackend{})
		app.RegisterIdeaInbox(client)
		app.EnablePrefsPersistence(prefsPath)
		tt := ui.NewTester(app.View, 1280, 820)
		app.openToolsModal(toolsTabGeneral)
		tt.Frame()
		if err := tt.Click("插件"); err != nil {
			t.Fatal(err)
		}
		return app, tt
	}
	click := func(tt *ui.Tester, label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	app, tt := openApp()
	idea, ok := app.pluginByID(ideainbox.ID)
	if !ok || !app.pluginEnabled(idea) {
		t.Fatal("Idea Inbox should be enabled with a new preference file")
	}
	required, ok := app.pluginByID(publishTasksPluginID)
	if !ok || !app.pluginEnabled(required) || app.setPluginEnabled(required.id, false) == nil {
		t.Fatal("the publishing tasks plugin should always be enabled")
	}
	if _, found := tt.Find("系统必需 · 始终启用"); !found {
		t.Fatal("required plugin status is missing from settings")
	}
	if _, found := tt.Find("启用发布任务"); found {
		t.Fatal("required plugin has a toggle")
	}
	outDir := os.Getenv("PLANET_SNAPSHOT_DIR")
	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
		savePNG(t, outDir, "plugins-light-enabled.png", tt)
	}
	click(tt, "启用灵感收集箱")
	if app.pluginEnabled(idea) {
		t.Fatal("did not disable Idea Inbox through settings")
	}
	if outDir != "" {
		tt.SetDark(true)
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
		savePNG(t, outDir, "plugins-dark-disabled.png", tt)
	}
	click(tt, "关闭")
	for _, label := range []string{"灵感收集箱", "记录灵感", "查看灵感"} {
		if _, found := tt.Find(label); found {
			t.Errorf("disabled plugin entry %q is still visible", label)
		}
	}
	click(tt, "发布任务")
	if !app.publicationHistory.open {
		t.Fatal("required plugin's navigation did not open publishing tasks")
	}
	app.Close()

	app, tt = openApp()
	defer app.Close()
	if app.pluginEnabled(idea) {
		t.Fatal("disabled state was lost after restarting")
	}
	click(tt, "启用灵感收集箱")
	if !app.pluginEnabled(idea) {
		t.Fatal("did not enable Idea Inbox through settings")
	}
	click(tt, "关闭")
	click(tt, "灵感收集箱")
	if got := tt.Menu(); !slices.Equal(got, []string{"查看灵感", "记录灵感"}) {
		t.Fatalf("unexpected Idea Inbox menu: %v", got)
	}
	if err := tt.ChooseMenuItem("查看灵感"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for app.ideaInbox.pending != nil && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if _, found := tt.Find("已保存的写作灵感"); !found {
		t.Fatal("re-enabled plugin did not display the saved idea")
	}
	restarted, _ := openApp()
	defer restarted.Close()
	if !restarted.pluginEnabled(idea) {
		t.Fatal("enabled state was lost after restarting")
	}
}

func TestOptionalBuiltInPluginsActivation(t *testing.T) {
	prefsPath := filepath.Join(t.TempDir(), "nativeui-layout.json")
	backend := &fakeBackend{aiConfig: services.AIConfig{Model: "saved-model"}}
	openApp := func() (*App, *ui.Tester) {
		app := New(backend)
		app.EnablePrefsPersistence(prefsPath)
		tt := ui.NewTester(app.View, 1280, 820)
		tt.Frame()
		return app, tt
	}
	click := func(tt *ui.Tester, label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	optional := []struct{ id, title string }{
		{aiAssistantPluginID, "AI 助手"},
		{tipCreatorPluginID, "打赏创作者"},
	}

	app, tt := openApp()
	app.openPlugin(aiAssistantPluginID)
	app.openToolsModal(toolsTabAI)
	app.openAIConfigSheet()
	app.toolsModal.aiPrompt = "disabled"
	app.sendAIPrompt()
	app.probeAIService("")
	app.openPlugin(tipCreatorPluginID)
	app.openToolsModal(toolsTabTip)
	app.openTipModal("planetable.eth")
	if app.toolsModal.open || app.toolsModal.aiModalOpen || app.tipModalOpen ||
		len(app.toolsModal.aiHistory) != 0 || len(app.toolsModal.aiProbe.Models) != 0 {
		t.Fatal("a disabled plugin accepted a command")
	}
	app.openToolsModal(toolsTabGeneral)
	tt.Frame()
	for _, plugin := range optional {
		if app.pluginEnabledByID(plugin.id) {
			t.Fatalf("%s started enabled", plugin.id)
		}
		if _, found := tt.Find(plugin.title); found {
			t.Fatalf("a disabled plugin is shown outside the plugin list: %s", plugin.title)
		}
	}
	for _, plugin := range optional {
		app.toolsModal.search = plugin.title
		tt.Frame()
		click(tt, plugin.title+" (智能与扩展 · 插件)")
		if app.toolsModal.tab != toolsTabPlugins || app.toolsModal.aiModalOpen || app.tipModalOpen {
			t.Fatalf("search opened a disabled plugin: %s", plugin.title)
		}
		click(tt, "启用"+plugin.title)
		if !app.pluginEnabledByID(plugin.id) {
			t.Fatalf("settings did not enable %s", plugin.title)
		}
	}
	app.Close()

	app, tt = openApp()
	for _, plugin := range optional {
		if !app.pluginEnabledByID(plugin.id) {
			t.Fatalf("restart lost the enabled state for %s", plugin.title)
		}
	}
	click(tt, "AI 助手")
	if app.toolsModal.tab != toolsTabAI || !tt.HasText("saved-model") {
		t.Fatal("the enabled AI entry did not load its saved configuration")
	}
	app.openAIConfigSheet()
	if err := app.setPluginEnabled(aiAssistantPluginID, false); err != nil {
		t.Fatal(err)
	}
	if app.toolsModal.aiModalOpen || app.toolsModal.tab != toolsTabPlugins {
		t.Fatal("disabling AI left its page or configuration sheet open")
	}
	app.openToolsModal(toolsTabTip)
	app.openPlugin(tipCreatorPluginID)
	if !app.tipModalOpen {
		t.Fatal("the enabled tipping plugin did not open its payment sheet")
	}
	if err := app.setPluginEnabled(tipCreatorPluginID, false); err != nil {
		t.Fatal(err)
	}
	if app.tipModalOpen || app.toolsModal.tab != toolsTabPlugins {
		t.Fatal("disabling tipping left its page or payment sheet open")
	}
	app.Close()

	app, _ = openApp()
	defer app.Close()
	for _, plugin := range optional {
		if app.pluginEnabledByID(plugin.id) {
			t.Fatalf("restart lost the disabled state for %s", plugin.title)
		}
	}
}

func TestPluginPreferenceWriteFailureLeavesPluginEnabled(t *testing.T) {
	app := New(&fakeBackend{})
	app.RegisterIdeaInbox(&testIdeaClient{})
	file := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	app.prefsPath = filepath.Join(file, "nativeui-layout.json")
	if err := app.setPluginEnabled(ideainbox.ID, false); err == nil {
		t.Fatal("expected a preference write failure")
	}
	idea, _ := app.pluginByID(ideainbox.ID)
	if !app.pluginEnabled(idea) {
		t.Fatal("failed preference write left the plugin disabled")
	}
	if err := app.setPluginEnabled(aiAssistantPluginID, true); err == nil || app.pluginEnabledByID(aiAssistantPluginID) {
		t.Fatal("failed preference write did not roll back enabling a plugin")
	}
}

type cancelledIdeaCall struct {
	started   chan struct{}
	cancelled chan struct{}
}

func (c cancelledIdeaCall) Call(ctx context.Context, _ string, _ ideainbox.Request) (ideainbox.Result, error) {
	close(c.started)
	<-ctx.Done()
	close(c.cancelled)
	return ideainbox.Result{Draft: &ideainbox.DraftRef{SiteID: "late", DraftID: "late"}}, nil
}

func TestStoppingIdeaInboxCancelsPendingAction(t *testing.T) {
	client := cancelledIdeaCall{started: make(chan struct{}), cancelled: make(chan struct{})}
	app := New(&fakeBackend{})
	defer app.Close()
	app.RegisterIdeaInbox(client)
	app.openPlugin(ideainbox.ID)
	select {
	case <-client.started:
	case <-time.After(time.Second):
		t.Fatal("plugin call did not start")
	}
	app.openIdeaCapture()
	done := app.ideaInbox.pending
	if err := app.setPluginEnabled(ideainbox.ID, false); err != nil {
		t.Fatal(err)
	}
	select {
	case <-client.cancelled:
	case <-time.After(time.Second):
		t.Fatal("stopping Idea Inbox did not cancel the action")
	}
	// The cancelled slot receives a reply from a worker finishing at the
	// same time as the toggle. That reply cannot navigate or reopen a sheet.
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancelled action did not release the background goroutine")
	}
	app.finishIdeaAction()
	if app.mode != viewOverview || app.ideaInbox.captureOpen || app.ideaInbox.pending != nil || app.activeDraftID != "" {
		t.Fatal("the stopped plugin still owns visible UI")
	}
	if app.runIdeaAction("view.open", ideainbox.Request{}) {
		t.Fatal("disabled plugin accepted a new action")
	}
}
