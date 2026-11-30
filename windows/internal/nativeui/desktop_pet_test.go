package nativeui

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"windows/internal/desktoppet"
)

func TestDesktopPetPreferencesRestore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nativeui-layout.json")
	if err := os.WriteFile(path, []byte(`{"locale":"en","sidebarWidth":260}`), 0o600); err != nil {
		t.Fatal(err)
	}
	app := New(&fakeBackend{})
	app.EnablePrefsPersistence(path)
	if app.desktopPetPrefs != (desktopPetPrefs{}) || app.DesktopPetEnabled() {
		t.Fatal("legacy preferences must start with the desktop pet disabled")
	}

	app.desktopPetPrefs.Enabled = true
	app.rememberDesktopPetPosition(image.Pt(-152, 0))
	restored := New(&fakeBackend{})
	restored.EnablePrefsPersistence(path)
	want := desktopPetPrefs{Enabled: true, X: -152, Y: 0, Positioned: true}
	if got := restored.desktopPetPrefs; got != want {
		t.Fatalf("restored desktop pet preferences = %+v, want %+v", got, want)
	}
	if restored.Locale() != LocaleEn || restored.sidebarWidth != 260 {
		t.Fatal("saving the desktop pet must preserve other layout preferences")
	}
}

func TestDesktopPetMenuSavesHiddenVisibility(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nativeui-layout.json")
	if err := os.WriteFile(path, []byte(`{"locale":"en","desktopPet":{"enabled":true,"positioned":true,"x":93,"y":81}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	app := New(&fakeBackend{})
	app.EnablePrefsPersistence(path)
	app.desktopPet = &desktoppet.Window{}
	changes := 0
	app.SetOnDesktopPetChange(func() { changes++ })

	items := app.desktopPetVisibilityMenu().Items()
	if len(items) != 1 || items[0].Label != app.DesktopPetLabel() ||
		items[0].Type != mygo.MenuItemCheckbox || !items[0].IsChecked() {
		t.Fatal("visible pet should have one checked, localized visibility item")
	}
	items[0].SetChecked(false) // MyGo changes the check before dispatching Click.
	items[0].Click(items[0], nil)
	if app.DesktopPetEnabled() || changes != 1 {
		t.Fatal("clearing the menu item should hide the pet and notify the other controls")
	}

	restored := New(&fakeBackend{})
	restored.EnablePrefsPersistence(path)
	want := desktopPetPrefs{X: 93, Y: 81, Positioned: true}
	if got := restored.desktopPetPrefs; got != want {
		t.Fatalf("restored preferences = %+v, want %+v", got, want)
	}
}
