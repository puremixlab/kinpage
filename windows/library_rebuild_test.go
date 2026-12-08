package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

func TestFullRebuildReplacesTemplateAssetsAndRemovedPages(t *testing.T) {
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	lib := &Library{}
	db, err := lib.open()
	if err != nil {
		t.Fatal(err)
	}
	site, err := db.CreateSite("Rebuild", "")
	if err != nil {
		t.Fatal(err)
	}
	post, err := db.SaveArticle(site.ID, "", "Post", "Initial content")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = lib.ApplyBuiltinTemplate(site.ID, "plain"); err != nil {
		t.Fatal(err)
	}
	if count, err := lib.RebuildSite(site.ID, false); err != nil || count != 1 {
		t.Fatalf("first rebuild: %d, %v", count, err)
	}
	output := filepath.Join(root, "sites", site.ID)
	if _, err := os.Stat(filepath.Join(output, post.ID, "index.html")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "assets", "old.css"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteArticle(site.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if count, err := lib.RebuildSite(site.ID, false); err != nil || count != 0 {
		t.Fatalf("second rebuild: %d, %v", count, err)
	}
	for _, name := range []string{post.ID, filepath.Join("assets", "old.css")} {
		if _, err := os.Stat(filepath.Join(output, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stale output %q: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(output, "index.html")); err != nil {
		t.Fatal(err)
	}
}
