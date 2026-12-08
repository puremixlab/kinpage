package nativeui

import (
	"context"
	"errors"
	"testing"
	"time"

	"windows/internal/store"
)

type cancellableVideoBackend struct {
	*fakeBackend
	started chan struct{}
}

func (b *cancellableVideoBackend) CompressDraftVideoContext(ctx context.Context, _, _, _, _ string) (store.Draft, error) {
	close(b.started)
	<-ctx.Done()
	return store.Draft{}, ctx.Err()
}

func TestVideoCompressionCancelsWhenItsDraftOrAttachmentGoesAway(t *testing.T) {
	const video = "clip.mp4"
	for _, action := range []struct {
		name string
		run  func(*App)
	}{
		{"remove attachment", func(a *App) { a.removeDraftAttachment(video) }},
		{"delete draft", (*App).deleteCurrentDraft},
		{"publish draft", (*App).publishCurrentDraft},
		{"close app", (*App).Close},
	} {
		t.Run(action.name, func(t *testing.T) {
			draft := store.Draft{ID: "draft", SiteID: "site", Title: "Draft", Content: "Article", Attachments: []string{video}}
			backend := &cancellableVideoBackend{
				fakeBackend: &fakeBackend{sites: []store.Site{{ID: "site", Name: "Site"}}, drafts: []store.Draft{draft}},
				started:     make(chan struct{}),
			}
			a := New(backend)
			t.Cleanup(a.Close)
			a.openDraft(draft)
			a.compressDraftVideo(video, "h264-720", "720p")
			task := a.videoCompression
			select {
			case <-backend.started:
			case <-time.After(5 * time.Second):
				t.Fatal("compression task did not start")
			}
			action.run(a)
			if a.videoCompression != nil {
				t.Fatal("the cancelled task still blocked new compression")
			}
			select {
			case err := <-task.done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("compression stopped with %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("compression kept running after the action")
			}
		})
	}
}
