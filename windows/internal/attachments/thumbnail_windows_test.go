//go:build windows

package attachments

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"windows/internal/mediainfo"
	"windows/internal/store"
)

func TestGenerateThumbnailFromRegisteredVideo(t *testing.T) {
	source := testVideo(t)
	root := t.TempDir()
	lib, _ := store.Open(root)
	site, _ := lib.CreateSite("Site", "")
	post, _ := lib.SaveArticle(site.ID, "", "Post", "")
	post, err := Add(root, lib, site.ID, post.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	os.Mkdir(filepath.Join(dest, post.ID), 0700)
	if err = GenerateVideoThumbnail(root, site, post, dest); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dest, post.ID, "_videoThumbnail.png"))
	if err != nil || len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("thumbnail: %x %v", data, err)
	}
}

func testVideo(t *testing.T) string {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg required to generate a test video")
	}
	source := filepath.Join(t.TempDir(), "clip.mp4")
	cmd := exec.CommandContext(t.Context(), ffmpeg, "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=160x90:d=2", "-c:v", "mpeg4", "-y", source)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("video: %s %v", b, err)
	}
	return source
}

func TestDraftVideoCompressionKeepsOriginalWhenCancelled(t *testing.T) {
	source := testVideo(t)
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Site", "")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := lib.SaveDraft(site.ID, "", "", "Draft", "")
	if err != nil {
		t.Fatal(err)
	}
	draft, err = AddDraft(root, lib, site.ID, draft.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(source)
	read := func() []byte {
		t.Helper()
		f, err := OpenDraftAttachment(root, draft, name)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var commitLock sync.Mutex
	before := read()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	const preset = mediainfo.VideoPresetH264720p
	if _, err := CompressDraftVideoContext(ctx, root, lib, site.ID, draft.ID, name, preset, &commitLock); err == nil {
		t.Fatal("cancelled transcode succeeded")
	}
	if !bytes.Equal(read(), before) {
		t.Fatal("cancelled transcode replaced the original")
	}
	if _, err := CompressDraftVideoContext(t.Context(), root, lib, site.ID, draft.ID, name, preset, &commitLock); err != nil {
		t.Fatal(err)
	}
	if result := read(); len(result) < 12 || string(result[4:8]) != "ftyp" || bytes.Equal(result, before) {
		t.Fatal("transcode did not replace the registered attachment with an MP4")
	}
}
