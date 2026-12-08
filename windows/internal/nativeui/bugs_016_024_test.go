package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func TestBug016DeleteArticleMovesToTrashAndRestores(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "山野通信", Created: now, ContentRevision: 1, PublishedRevision: 1, LastPublishedCID: "cid1"}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "含附件文章", Content: "正文 ![图](pic.png)", Attachments: []string{"pic.png"}, ContentRevision: 1, Created: now, Modified: now},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)
	app.selectSite("s1")
	app.deleteArticleID = "a1"
	app.deleteArticleTitle = "含附件文章"
	app.deleteArticleOpen = true
	tt.Frame()

	if !tt.HasText("移入后可在回收站恢复") {
		t.Fatal("expected delete dialog to explain article moves to Trash")
	}
	if err := tt.Click("移入回收站"); err != nil {
		t.Fatalf("confirm move to trash: %v", err)
	}
	if len(backend.articles) != 0 || len(backend.removedArticles) != 1 {
		t.Fatalf("expected article moved to trash, active=%d trash=%d", len(backend.articles), len(backend.removedArticles))
	}

	// Open Global Settings -> Trash and restore the article.
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("open settings popover: %v", err)
	}
	if err := tt.Click("更多设置…"); err != nil {
		t.Fatalf("open global settings: %v", err)
	}
	if err := tt.Click("回收站"); err != nil {
		t.Fatalf("switch to trash tab: %v", err)
	}
	if !tt.HasText("含附件文章") {
		t.Fatal("expected deleted article to appear in Trash")
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("restore article from trash: %v", err)
	}
	if len(backend.articles) != 1 || len(backend.removedArticles) != 0 {
		t.Fatalf("expected article restored, active=%d trash=%d", len(backend.articles), len(backend.removedArticles))
	}
	if len(backend.articles[0].Attachments) != 1 || backend.articles[0].Attachments[0] != "pic.png" {
		t.Fatalf("expected attachments restored intact: %+v", backend.articles[0].Attachments)
	}
}

func TestBug017ArticleListReflectsActualPublishStatus(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "测试站", Created: now, ContentRevision: 2, PublishedRevision: 1, LastPublishedCID: "cid1"}},
		drafts: []store.Draft{
			{ID: "d1", SiteID: "s1", Title: "保留草稿", Content: "草稿正文", Modified: now},
		},
		articles: []store.Article{
			{ID: "a-pub", SiteID: "s1", Title: "已发布旧文", Content: "旧文", ContentRevision: 1, Created: now.Add(-time.Hour), Modified: now.Add(-time.Hour)},
			{ID: "a-new", SiteID: "s1", Title: "正在发布新文", Content: "新文", ContentRevision: 2, Created: now, Modified: now},
		},
		publishJobs: []store.PublishJob{
			{Task: store.PublishTask{TaskID: "t1", SiteID: "s1", SiteName: "测试站", ArticleID: "a-new", Title: "正在发布新文", Status: store.PublishPublishing}},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)
	app.selectSite("s1")
	tt.Frame()

	if !tt.HasText("待发布 (1)") || !tt.HasText("发布中") {
		t.Fatal("expected pending section and publishing badge for in-flight article")
	}

	// Mark task failed: article must show failed badge, not published.
	backend.publishJobs[0].Task.Status = store.PublishFailed
	app.MarkPublicationJobsDirty()
	tt.Frame()
	if !tt.HasText("发布失败") {
		t.Fatal("expected failed badge when publish task fails")
	}

	// Mark revision published: article moves out of pending into published.
	backend.sites[0].PublishedRevision = 2
	backend.publishJobs[0].Task.Status = store.PublishCompleted
	app.MarkPublicationJobsDirty()
	app.Reload()
	tt.Frame()
	if tt.HasText("待发布 (1)") {
		t.Fatal("expected article to leave pending section once its revision is published")
	}

	// Editing one article must not turn untouched legacy (ContentRevision==0) published articles into pending.
	lastPub := now.Add(-10 * time.Minute)
	legacyArt := store.Article{ID: "a-legacy", SiteID: "s1", Title: "历史已发布文章", Content: "旧内容", ContentRevision: 0, Created: lastPub.Add(-time.Hour), Modified: lastPub.Add(-time.Minute)}
	editedArt := store.Article{ID: "a-edited", SiteID: "s1", Title: "刚修改的文章", Content: "新内容", ContentRevision: 3, Created: lastPub, Modified: now}
	backend.sites[0].LastPublished = &lastPub
	backend.sites[0].ContentRevision = 3
	backend.sites[0].PublishPending = true
	backend.articles = []store.Article{legacyArt, editedArt}
	app.Reload()
	if st := app.articlePublishStateFor(backend.sites[0], legacyArt); !st.published {
		t.Fatalf("expected untouched legacy article to remain published, got %+v", st)
	}
	if st := app.articlePublishStateFor(backend.sites[0], editedArt); st.published {
		t.Fatalf("expected newly edited article to be pending, got %+v", st)
	}
}

func TestBug018PreventDuplicatePublishOfUnmodifiedInFlightArticle(t *testing.T) {
	now := time.Now().Add(-5 * time.Minute)
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "测试站", Created: now, ContentRevision: 1}},
		articles: []store.Article{
			{ID: "a1", SiteID: "s1", Title: "进行中的文章", Content: "正文内容", ContentRevision: 1, Created: now, Modified: now},
		},
		publishJobs: []store.PublishJob{
			{Task: store.PublishTask{TaskID: "t1", SiteID: "s1", SiteName: "测试站", ArticleID: "a1", Title: "进行中的文章", Status: store.PublishPublishing}},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)
	app.selectSite("s1")
	app.openArticleForEdit(backend.articles[0])
	tt.Frame()

	// Unmodified article in-flight: calling publishCurrentDraft must not duplicate task or touch Modified.
	app.publishCurrentDraft()
	if len(backend.publishJobs) != 1 {
		t.Fatalf("expected no duplicate publish job, got %d", len(backend.publishJobs))
	}
	if !backend.articles[0].Modified.Equal(now) {
		t.Fatalf("expected article Modified unchanged, got %v want %v", backend.articles[0].Modified, now)
	}
	if !app.publicationHistory.open || app.publicationHistory.taskID != "t1" {
		t.Fatal("expected duplicate publish attempt to focus existing publish task")
	}

	// Modifying content allows queueing a new version.
	app.publicationHistory.open = false
	app.editorTitle = "进行中的文章（修订版）"
	tt.Frame()
	if !tt.HasText("排队发布") {
		t.Fatal("expected queue publish label when editing during active publication")
	}
	app.publishCurrentDraft()
	if len(backend.publishJobs) != 2 {
		t.Fatalf("expected modified version to enqueue second job, got %d", len(backend.publishJobs))
	}
}

func TestBug019BlankArticlePublishDoesNotLeaveEmptyDraft(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "测试站", Created: now}},
	}
	app := New(backend)
	app.selectSite("s1")
	app.startNewDraft("s1")

	app.publishCurrentDraft()

	if !app.statusIsErr || app.statusText == "" {
		t.Fatalf("expected validation error for blank title, got err=%v msg=%q", app.statusIsErr, app.statusText)
	}
	if len(backend.drafts) != 0 {
		t.Fatalf("expected 0 drafts after failed blank publish, got %d", len(backend.drafts))
	}
	if len(backend.publishJobs) != 0 {
		t.Fatalf("expected 0 publish jobs after failed blank publish, got %d", len(backend.publishJobs))
	}
}

func TestBug020SiteToolbarQuickPostDefaultsToCurrentSite(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{
			{ID: "sA", Name: "站点A", Created: now},
			{ID: "sB", Name: "站点B", Created: now},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 820)

	// Remember B from a previous quick post.
	app.quickPostSiteID = "sB"

	// Switch to site A and click Quick Post in site toolbar.
	app.selectSite("sA")
	tt.Frame()
	if err := tt.Click("快捷发文"); err != nil {
		t.Fatalf("click quick post in site A toolbar: %v", err)
	}
	if app.quickPostSiteID != "sA" {
		t.Fatalf("expected quick post to default to current site sA, got %q", app.quickPostSiteID)
	}
}

func TestBug021DashboardAllAndSingleSiteShowConsistentDrafts(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{
			{ID: "sA", Name: "站点A", Created: now},
			{ID: "sB", Name: "站点B", Created: now},
		},
		drafts: []store.Draft{
			{ID: "d1", SiteID: "sA", Title: "唯一草稿111", Content: "内容", Modified: now},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 860)
	tt.Frame()

	// Even with 1 draft, Drafts filter chip is visible and card appears under All.
	if !tt.HasText("草稿 · 1") {
		t.Fatal("expected Drafts filter chip to be visible when 1 draft exists")
	}
	if !tt.HasText("唯一草稿111") {
		t.Fatal("expected sole draft to appear on dashboard under All")
	}
	if err := tt.Click("草稿 · 1"); err != nil {
		t.Fatalf("click drafts filter chip: %v", err)
	}
	if app.articleFilterSiteID != dashboardFilterDrafts || !tt.HasText("唯一草稿111") {
		t.Fatal("expected drafts filter to show the sole draft")
	}
}

func TestBug022And023ClearSiteToolbarEditorSaveAndGlobalSettingsEntry(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "站点一", Created: now}},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1280, 860)
	app.selectSite("s1")
	tt.Frame()

	for _, label := range []string{"写文章", "快捷发文", "站点设置", "发布站点"} {
		if !tt.HasText(label) {
			t.Fatalf("expected clear visible label %q in site workspace", label)
		}
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click settings popover: %v", err)
	}
	if !app.settingsPopoverOpen || !tt.HasText("界面语言") || !tt.HasText("更多设置…") {
		t.Fatal("expected clicking rail Settings to open docked common settings popover")
	}
	if moreRect, ok := tt.Find("更多设置…"); !ok || moreRect.W > 220 {
		t.Fatalf("expected settings popover width <= 220px sidebar min width, got ok=%v w=%.1f", ok, moreRect.W)
	}
	if err := tt.Click("更多设置…"); err != nil {
		t.Fatalf("click more settings: %v", err)
	}
	if !app.toolsModal.open || app.settingsPopoverOpen {
		t.Fatal("expected More Settings to open full global settings and close popover")
	}
	app.toolsModal.open = false
	tt.Frame()

	// Open editor and verify distinct Save Draft button.
	if err := tt.Click("写文章"); err != nil {
		t.Fatalf("click write post: %v", err)
	}
	app.editorTitle = "草稿测试"
	tt.Frame()
	if !tt.HasText("未保存") || !tt.HasText("保存草稿") {
		t.Fatal("expected both Unsaved status and explicit Save Draft button in editor")
	}
	if err := tt.Click("保存草稿"); err != nil {
		t.Fatalf("click save draft: %v", err)
	}
	if len(backend.drafts) != 1 || len(backend.publishJobs) != 0 {
		t.Fatalf("save draft should persist draft without enqueuing publish, drafts=%d jobs=%d", len(backend.drafts), len(backend.publishJobs))
	}
}

func TestBug024BadgeHideScopeIsExplicitAndReversible(t *testing.T) {
	now := time.Now()
	backend := &fakeBackend{
		sites: []store.Site{{ID: "s1", Name: "站点一", Created: now}},
		activity: []store.DailyActivity{
			{Date: now.Format("2006-01-02"), Articles: 1, Drafts: 1},
		},
	}
	app := New(backend)
	tt := ui.NewTester(app.View, 1360, 900)
	app.badgeWallOpen = true
	tt.Frame()

	if !tt.HasText("隐藏写作台全部徽章") || !tt.HasText("关闭详情") {
		t.Fatal("expected badge detail modal to clearly distinguish hiding all desk badges from closing detail")
	}
	if err := tt.Click("隐藏写作台全部徽章"); err != nil {
		t.Fatalf("click hide all desk badges: %v", err)
	}
	if !app.badgesHidden {
		t.Fatal("expected badgesHidden=true")
	}
	if err := tt.Click("关闭详情"); err != nil {
		t.Fatalf("click close detail: %v", err)
	}
	tt.Frame()
	if !tt.HasText("展开徽章") {
		t.Fatal("expected explicit expand badges pill on dashboard after hiding")
	}
}
