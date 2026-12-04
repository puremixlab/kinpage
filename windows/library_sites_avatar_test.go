package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"windows/internal/store"
)

func TestSyncSiteAvatarAssetsAtRootUpdatesAndRemovesFiles(t *testing.T) {
	root := t.TempDir()
	siteID := "SITE-1"
	siteDir := filepath.Join(root, "sites", siteID)
	if err := os.MkdirAll(siteDir, 0700); err != nil {
		t.Fatal(err)
	}

	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	img.SetNRGBA(0, 0, color.NRGBA{R: 12, G: 120, B: 220, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

	if err := syncSiteAvatarAssetsAtRoot(nil, root, store.Site{ID: siteID, AvatarPNG: encoded}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(siteDir, "avatar.png"))
	if err != nil || !bytes.Equal(got, buf.Bytes()) {
		t.Fatalf("expected avatar.png synced, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(siteDir, "favicon.ico")); err != nil {
		t.Fatalf("expected favicon.ico synced: %v", err)
	}

	if err := syncSiteAvatarAssetsAtRoot(nil, root, store.Site{ID: siteID, AvatarPNG: ""}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"avatar.png", "favicon.ico"} {
		if _, err := os.Stat(filepath.Join(siteDir, name)); !os.IsNotExist(err) {
			t.Fatalf("expected %s removed when avatar cleared, err=%v", name, err)
		}
	}
}
