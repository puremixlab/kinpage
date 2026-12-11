package ideainbox

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"windows/internal/appplugin"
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
	client := &Client{Runner: runner, SaveDraft: func(draft Draft) (DraftRef, error) {
		if draft.IdeaID != note.Selected.ID || draft.SiteID != "site-2" || draft.Markdown != note.Selected.Text {
			t.Fatalf("unexpected approved draft: %+v", draft)
		}
		return DraftRef{SiteID: draft.SiteID, DraftID: "draft-2"}, nil
	}}
	result, err := client.Call(ctx, "view.action", Request{Action: "write-draft", IdeaID: note.Selected.ID,
		Draft: Draft{IdeaID: note.Selected.ID, SiteID: "site-2", Title: note.Selected.Title, Markdown: note.Selected.Text}})
	if err != nil || result.Draft == nil || result.Draft.DraftID != "draft-2" {
		t.Fatalf("write draft = %+v, %v", result, err)
	}
}
