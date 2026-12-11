package nativeui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/ideainbox"
	"windows/internal/store"
)

type testIdeaClient struct {
	entries   []ideainbox.Entry
	lastDraft ideainbox.Draft
}

func (c *testIdeaClient) Call(_ context.Context, _ string, req ideainbox.Request) (ideainbox.Result, error) {
	result := ideainbox.Result{}
	switch req.Action {
	case "add-idea":
		entry := ideainbox.Entry{ID: "note", Title: req.Text, Text: req.Text, OwnText: true}
		c.entries = append(c.entries, entry)
		result.Selected = &entry
	case "capture-link":
		entry := ideainbox.Entry{ID: "article", Title: "如何分开起草和校对", Text: "先写后改", SourceURL: req.URL}
		c.entries = append(c.entries, entry)
		result.Selected = &entry
	case "write-draft":
		c.lastDraft = req.Draft
		result.Draft = &ideainbox.DraftRef{SiteID: req.Draft.SiteID, DraftID: "d2"}
	default:
		for _, entry := range c.entries {
			if entry.ID == req.IdeaID {
				result.Selected = &entry
			}
		}
	}
	result.Entries = append([]ideainbox.Entry(nil), c.entries...)
	result.Total = len(result.Entries)
	return result, nil
}

func TestIdeaInboxNativeFlow(t *testing.T) {
	const source = "https://example.org/story"
	client := &testIdeaClient{}
	app := New(&fakeBackend{
		sites:  []store.Site{{ID: "s1", Name: "技术日志"}, {ID: "s2", Name: "个人站点"}},
		drafts: []store.Draft{{ID: "d2", SiteID: "s2", Title: "如何分开起草和校对", Content: "示例草稿"}},
	})
	app.RegisterIdeaInbox(client)
	tt := ui.NewTester(app.View, 1280, 820)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	wait := func() {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for app.ideaInbox.pending != nil && time.Now().Before(deadline) {
			tt.Frame()
			time.Sleep(time.Millisecond)
		}
		if app.ideaInbox.pending != nil {
			t.Fatal("idea action did not complete")
		}
		tt.Frame()
	}
	tt.Frame()
	if _, found := tt.Find("记录灵感"); found {
		t.Fatal("capture should only be available within the Idea Inbox workspace")
	}
	if _, found := tt.Find("从灵感起草"); found {
		t.Fatal("the writing desk still has a separate Idea Inbox entry")
	}
	click("灵感收集箱")
	wait()
	if app.mode != viewPlugin || app.activePlugin != ideainbox.ID || len(tt.Menu()) != 0 || app.ideaInbox.captureOpen {
		t.Fatal("left navigation should open the workspace directly")
	}
	click("记录灵感")
	app.ideaInbox.captureText = "随时记录的想法"
	tt.Frame()
	click("保存灵感")
	wait()
	if len(client.entries) != 1 || app.ideaInbox.captureOpen || app.mode != viewPlugin {
		t.Fatal("capture did not save the idea and return to the workspace")
	}
	click("写作台")
	app.startNewDraft("s1")
	app.editorTitle = "未保存的文字"
	tt.Frame()
	click("灵感收集箱")
	click("取消")
	if !app.editing || app.editorTitle != "未保存的文字" {
		t.Fatal("canceling navigation should keep unsaved edits")
	}
	click("灵感收集箱")
	click("放弃更改")
	wait()
	click("记录灵感")
	click("文章链接")
	app.ideaInbox.captureURL = source
	tt.Frame()
	click("抓取文章")
	wait()
	if app.ideaInbox.data.Selected == nil || app.ideaInbox.data.Selected.SourceURL != source {
		t.Fatal("captured article was not selectable in the workspace")
	}
	click("写成草稿")
	click("个人站点")
	if app.ideaInbox.draftSiteID != "s2" {
		t.Fatal("destination site selector did not change the target")
	}
	click("保存到站点草稿")
	wait()
	if !app.editing || app.activeDraftID != "d2" || client.lastDraft.SiteID != "s2" ||
		!strings.Contains(client.lastDraft.Markdown, source) || app.ideaInbox.draftOpen {
		t.Fatalf("expected the draft editor for selected site with a source link, got %+v", client.lastDraft)
	}
}
