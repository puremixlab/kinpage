package ideainbox

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"windows/internal/appplugin"
	"windows/internal/store"
)

func TestIdeaInboxWorker(t *testing.T) {
	if len(os.Args) > 2 && os.Args[len(os.Args)-2] == "--idea-test-worker" {
		if err := Serve(os.Stdin, os.Stdout, os.Args[len(os.Args)-1]); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runner := appplugin.NewRunner(Manifest(), exe, "-test.run=^TestIdeaInboxWorker$", "--", "--idea-test-worker", t.TempDir())
	ctx := context.Background()
	call := func(method string, input Request, callback appplugin.Callback) Result {
		t.Helper()
		var result Result
		if err := runner.Call(ctx, method, input, &result, callback); err != nil {
			t.Fatal(err)
		}
		return result
	}
	note := call("view.action", Request{Action: "add-idea", Text: "留一点时间校对\n下次试试"}, nil)
	if note.Selected == nil || note.Selected.Title != "留一点时间校对" || note.Total != 1 {
		t.Fatalf("saved note = %+v", note)
	}
	calls := 0
	fetch := func(_ context.Context, msg appplugin.Message) (any, error) {
		var address string
		if err := json.Unmarshal(msg.Payload, &address); err != nil || msg.Method != "web.fetchArticle" || address != "https://example.org/story" {
			t.Fatalf("unexpected fetch: %+v", msg)
		}
		calls++
		return appplugin.Article{Title: "分两轮写作", Excerpt: "先写后改", SourceURL: "https://example.org/article"}, nil
	}
	link := Request{Action: "capture-link", URL: "https://EXAMPLE.org/story#details"}
	article := call("task.run", link, fetch)
	again := call("task.run", Request{Action: "capture-link", URL: "https://example.org/article"}, fetch)
	if article.Selected == nil || again.Selected == nil || again.Selected.ID != article.Selected.ID || calls != 1 || again.Total != 2 {
		t.Fatalf("expected duplicate source to select saved idea, got %+v and %d requests", again, calls)
	}
	failed := call("task.run", Request{Action: "capture-link", URL: "https://example.org/missing"}, func(context.Context, appplugin.Message) (any, error) {
		return nil, errors.New("no-article")
	})
	if failed.Selected == nil || failed.Selected.Status == "" || failed.Selected.InputURL == "" {
		t.Fatalf("failed fetch did not preserve link: %+v", failed)
	}
	recovered := call("view.open", Request{IdeaID: note.Selected.ID}, nil)
	if recovered.Total != 3 || recovered.Selected == nil || recovered.Selected.Text != note.Selected.Text {
		t.Fatalf("new process did not reload saved ideas: %+v", recovered)
	}
	library, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	site, err := library.CreateSite("Draft site", "")
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{Runner: runner, SaveDraft: func(draft Draft) (DraftRef, error) {
		if draft.IdeaID != note.Selected.ID || draft.SiteID != site.ID || draft.Markdown != note.Selected.Text {
			t.Fatalf("unexpected approved draft: %+v", draft)
		}
		saved, err := library.SavePluginDraft(draft.SiteID, ID+":"+draft.IdeaID, draft.Title, draft.Markdown)
		return DraftRef{SiteID: saved.SiteID, DraftID: saved.ID}, err
	}}
	result, err := client.Call(ctx, "view.action", Request{Action: "write-draft", IdeaID: note.Selected.ID,
		Draft: Draft{IdeaID: note.Selected.ID, SiteID: site.ID, Title: note.Selected.Title, Markdown: note.Selected.Text}})
	if err != nil || result.Draft == nil || result.Draft.DraftID == "" {
		t.Fatalf("write draft = %+v, %v", result, err)
	}
	deleteRequest := Request{Action: "delete-idea", IdeaID: note.Selected.ID}
	deleted := call("view.action", deleteRequest, nil)
	if deleted.Total != 2 || deleted.Selected != nil || len(deleted.Entries) != 2 ||
		deleted.Entries[0].ID != failed.Selected.ID || deleted.Entries[1].ID != article.Selected.ID {
		t.Fatalf("delete should remove only the selected idea: %+v", deleted)
	}
	reopened := call("view.open", Request{IdeaID: note.Selected.ID}, nil)
	if reopened.Total != 2 || reopened.Selected != nil {
		t.Fatalf("deleted idea returned in a new worker: %+v", reopened)
	}
	retry := call("view.action", deleteRequest, nil)
	if retry.Total != 2 || retry.Selected != nil {
		t.Fatalf("retry changed the remaining ideas: %+v", retry)
	}
	_, saved, _, err := library.DraftSnapshot(site.ID, result.Draft.DraftID)
	if err != nil || saved.Content != note.Selected.Text {
		t.Fatalf("deleting the source idea changed the saved draft: %+v, %v", saved, err)
	}
}

func TestDeleteIdeaOnLastPage(t *testing.T) {
	entries := make([]Entry, PageSize+1)
	for i := range entries {
		entries[i].ID = strconv.Itoa(i + 1)
	}
	entries[PageSize].Status = "fetch-failed"
	path := filepath.Join(t.TempDir(), "ideas.json")
	if err := writeEntries(path, entries); err != nil {
		t.Fatal(err)
	}
	id := entries[PageSize].ID
	result, err := invoke(path, nil, "view.action", Request{Action: "delete-idea", IdeaID: id, Offset: PageSize})
	if err != nil || result.Offset != 0 || len(result.Entries) != PageSize || result.Total != PageSize || result.Selected != nil {
		t.Fatalf("delete should return the previous page: %+v, %v", result, err)
	}
	_, err = invoke(path, nil, "view.action", Request{Action: "add-idea", IdeaID: id, Text: "Stale edit"})
	if err == nil {
		t.Fatal("saving to a removed idea should fail")
	}
}
