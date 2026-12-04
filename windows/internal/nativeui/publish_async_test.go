package nativeui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"windows/internal/publisher"
	"windows/internal/store"
)

func TestNativeUIEditorArticlePublishTriggersSitePublication(t *testing.T) {
	site := store.Site{ID: "s1", Name: "文章发布测试"}
	draft := store.Draft{ID: "d1", SiteID: site.ID, Title: "初稿", Content: "正文"}
	backend := &fakeBackend{sites: []store.Site{site}, drafts: []store.Draft{draft}, holdPublishes: true}
	app := New(backend)
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	for _, label := range []string{site.Name, "✎ " + draft.Title, "发布"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if len(backend.articles) != 1 || app.editing {
		t.Fatalf("local article save did not complete: articles=%d editing=%v", len(backend.articles), app.editing)
	}
	if len(backend.publishJobs) != 1 || backend.publishJobs[0].Task.SiteID != site.ID ||
		backend.publishJobs[0].Task.ArticleID != backend.articles[0].ID {
		t.Fatalf("editor did not queue the saved article: %+v", backend.publishJobs)
	}
	if app.statusIsErr || !strings.Contains(app.statusText, "正在发布") {
		t.Fatalf("editor Publish did not report site publishing status: %q", app.statusText)
	}
}

func TestNativeUIPublishSiteClickReturnsWhileRequestIsPending(t *testing.T) {
	site := store.Site{ID: "s1", Name: "站点发布测试"}
	backend := &fakeBackend{sites: []store.Site{site}, holdPublishes: true}
	app := New(backend)
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(site.Name); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("发布站点"); err != nil {
		t.Fatal(err)
	}
	if !app.HasPendingPublications() || len(backend.publishJobs) != 1 || backend.publishJobs[0].Task.SiteID != site.ID {
		t.Fatalf("site publish did not return with a pending shared job: %+v", backend.publishJobs)
	}
}

func TestNativeUIPublishGlobalToolbarPillAndStages(t *testing.T) {
	site1 := store.Site{ID: "s1", Name: "山野通信"}
	site2 := store.Site{ID: "s2", Name: "设计观察"}
	backend := &fakeBackend{sites: []store.Site{site1, site2}, holdPublishes: true}
	app := New(backend)
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	app.selectSite(site1.ID)
	tt.Frame()
	app.triggerPublishSite(site1)
	app.triggerPublishSite(site2)
	tt.Frame()
	if !tt.HasText("正在生成静态站点…") || !tt.HasText("+1 排队") || !tt.HasText("发布中") || !tt.HasText("排队中") {
		t.Fatal("expected the active and queued sites in the toolbar and sidebar")
	}

	backend.publishJobs[0].Stage = int32(publisher.StagePublishingIPNS)
	app.MarkPublicationJobsDirty()
	tt.Frame()
	if !tt.HasText("正在发布到 IPNS…") {
		t.Fatal("expected live IPNS stage text in the top toolbar")
	}
	if err := tt.Click("写作台"); err != nil {
		t.Fatal(err)
	}
	if app.mode != viewOverview || !tt.HasText("正在发布到 IPNS…") || !tt.HasText("+1 排队") {
		t.Fatal("expected global publish pill on the Writing Desk")
	}

	if err := tt.Click("山野通信：正在发布到 IPNS…（点击定位到该站点）"); err != nil {
		t.Fatalf("click publish status pill: %v", err)
	}
	if app.mode != viewSite || app.selectedSiteID != site1.ID {
		t.Fatalf("publish pill navigated to mode=%v site=%q", app.mode, app.selectedSiteID)
	}

	for i := range backend.publishJobs {
		backend.publishJobs[i].Task.Status = store.PublishCompleted
	}
	app.MarkPublicationJobsDirty()
	tt.Frame()
	if app.HasPendingPublications() || tt.HasText("正在发布到 IPNS…") || tt.HasText("发布中") || tt.HasText("排队中") {
		t.Fatal("expected the active and queued indicators to clear")
	}
}
