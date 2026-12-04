package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"windows/internal/nativeui"
)

func TestGlobalSettingsShowsRuntimeAppLogs(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	mygo.App.SetPath(mygo.PathResources, t.TempDir())
	t.Cleanup(func() {
		mygo.App.SetPath(mygo.PathUserData, "")
		mygo.App.SetPath(mygo.PathResources, "")
	})
	library := &Library{}
	library.ClearAppLogs("")
	t.Cleanup(func() { library.ClearAppLogs("") })

	startErr := library.SetIPFSEnabled(true)
	if startErr == nil {
		t.Fatal("expected IPFS startup to fail without the bundled Kubo executable")
	}

	app := nativeui.New(library)
	defer app.Close()
	app.SetLocale(nativeui.LocaleZhCN)
	tester := ui.NewTester(app.View, 1360, 860)
	tester.Frame()
	for _, label := range []string{"设置", "更多设置…", "应用日志"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	if !slices.ContainsFunc(tester.Texts(), func(line string) bool {
		return strings.HasSuffix(line, "[IPFS] "+startErr.Error())
	}) {
		t.Fatalf("app logs did not display the IPFS startup diagnostic: %v", tester.Texts())
	}
}
