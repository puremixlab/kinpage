package nativeui

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/publisher"
	"windows/internal/store"
)

type waitingPublishBackend struct {
	*fakeBackend
	started chan string
	release <-chan struct{}
	stageCh <-chan publisher.PublishStage
	calls   atomic.Int32
}

func (b *waitingPublishBackend) PublishSiteContext(ctx context.Context, siteID string) (publisher.Result, error) {
	b.calls.Add(1)
	if b.started != nil {
		b.started <- siteID
	}
	if b.release != nil {
		for {
			select {
			case st := <-b.stageCh:
				publisher.ReportStage(ctx, st)
			case <-b.release:
				return b.fakeBackend.PublishSiteContext(ctx, siteID)
			case <-ctx.Done():
				return publisher.Result{}, ctx.Err()
			}
		}
	}
	return b.fakeBackend.PublishSiteContext(ctx, siteID)
}

func TestNativeUIEditorArticlePublishTriggersSitePublication(t *testing.T) {
	site := store.Site{ID: "s1", Name: "文章发布测试"}
	draft := store.Draft{ID: "d1", SiteID: site.ID, Title: "初稿", Content: "正文"}
	release := make(chan struct{})
	backend := &waitingPublishBackend{
		fakeBackend: &fakeBackend{
			sites:  []store.Site{site},
			drafts: []store.Draft{draft},
		},
		started: make(chan string, 1),
		release: release,
	}
	app := New(backend)
	t.Cleanup(func() {
		close(release)
		app.Close()
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(site.Name); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("✎ " + draft.Title); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("发布"); err != nil {
		t.Fatal(err)
	}
	if len(backend.articles) != 1 || app.editing {
		t.Fatalf("local article save did not complete: articles=%d editing=%v", len(backend.articles), app.editing)
	}
	select {
	case gotSiteID := <-backend.started:
		if gotSiteID != site.ID {
			t.Fatalf("published site %q, want %q", gotSiteID, site.ID)
		}
	case <-time.After(time.Second):
		t.Fatal("editor Publish did not automatically start site publication")
	}
	if calls := backend.calls.Load(); calls != 1 {
		t.Fatalf("editor Publish requested %d site publications, want 1", calls)
	}
	if app.statusIsErr || !strings.Contains(app.statusText, "正在发布") {
		t.Fatalf("editor Publish did not report site publishing status: %q", app.statusText)
	}
}

func TestNativeUIPublishSiteClickReturnsWhileRequestIsPending(t *testing.T) {
	site := store.Site{ID: "s1", Name: "站点发布测试"}
	release := make(chan struct{})
	backend := &waitingPublishBackend{
		fakeBackend: &fakeBackend{sites: []store.Site{site}},
		started:     make(chan string, 1),
		release:     release,
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(site.Name); err != nil {
		t.Fatal(err)
	}

	clickFinished := make(chan struct{})
	var clickErr error
	go func() {
		defer close(clickFinished)
		clickErr = tt.Click("发布站点")
	}()
	t.Cleanup(func() {
		close(release)
		select {
		case <-clickFinished:
		case <-time.After(5 * time.Second):
			t.Error("publish click still blocked after releasing the backend")
		}
	})

	select {
	case siteID := <-backend.started:
		if siteID != site.ID {
			t.Fatalf("publishing site %q, want %q", siteID, site.ID)
		}
	case <-time.After(5 * time.Second):
		select {
		case <-clickFinished:
			if clickErr != nil {
				t.Fatal(clickErr)
			}
		default:
		}
		t.Fatal("publish request did not reach the backend")
	}
	select {
	case <-clickFinished:
		if clickErr != nil {
			t.Fatal(clickErr)
		}
	case <-time.After(time.Second):
		t.Fatal("publish site click blocked the UI frame while the request was pending")
	}
}

func TestNativeUIPublishGlobalToolbarPillAndStages(t *testing.T) {
	site1 := store.Site{ID: "s1", Name: "山野通信"}
	site2 := store.Site{ID: "s2", Name: "设计观察"}
	release := make(chan struct{})
	stageCh := make(chan publisher.PublishStage, 4)
	backend := &waitingPublishBackend{
		fakeBackend: &fakeBackend{sites: []store.Site{site1, site2}},
		started:     make(chan string, 2),
		release:     release,
		stageCh:     stageCh,
	}
	app := New(backend)
	t.Cleanup(func() {
		app.Close()
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	// Start publishing site1 and queue site2.
	app.selectSite(site1.ID)
	tt.Frame()
	app.triggerPublishSite(site1)
	select {
	case got := <-backend.started:
		if got != site1.ID {
			t.Fatalf("started %q, want %q", got, site1.ID)
		}
	case <-time.After(time.Second):
		t.Fatal("publish did not start")
	}
	app.triggerPublishSite(site2)
	tt.Frame()

	// Global top-toolbar pill and sidebar status badges are visible on site view.
	if !tt.HasText("正在生成静态站点…") || !tt.HasText("+1 排队") || !tt.HasText("发布中") || !tt.HasText("排队中") {
		t.Fatalf("expected initial publish stage pill and sidebar badges to be visible")
	}

	// Report IPNS stage and verify live update.
	stageCh <- publisher.StagePublishingIPNS
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if tt.HasText("正在发布到 IPNS…") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !tt.HasText("正在发布到 IPNS…") {
		t.Fatalf("expected live IPNS stage text in top-toolbar pill")
	}

	// Switch to Writing Desk (写作台): global pill stays visible in the top toolbar.
	if err := tt.Click("写作台"); err != nil {
		t.Fatal(err)
	}
	if app.mode != viewOverview {
		t.Fatalf("expected viewOverview, got %v", app.mode)
	}
	if !tt.HasText("正在发布到 IPNS…") || !tt.HasText("+1 排队") {
		t.Fatalf("expected global publish pill to persist on Writing Desk toolbar")
	}

	// Clicking the top-toolbar publish pill navigates back to the active site.
	if err := tt.Click("山野通信：正在发布到 IPNS…（点击定位到该站点）"); err != nil {
		t.Fatalf("click publish status pill: %v", err)
	}
	if app.mode != viewSite || app.selectedSiteID != site1.ID {
		t.Fatalf("clicking publish pill should navigate to %s, got mode=%v site=%q", site1.ID, app.mode, app.selectedSiteID)
	}

	// Release both publishes and confirm the pill clears once complete.
	close(release)
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if !app.HasPendingPublications() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if app.HasPendingPublications() {
		t.Fatal("expected publications to complete")
	}
	tt.Frame()
	if tt.HasText("正在发布到 IPNS…") || tt.HasText("发布中") || tt.HasText("排队中") {
		t.Fatal("expected publish pill and sidebar badges to clear after completion")
	}
}
