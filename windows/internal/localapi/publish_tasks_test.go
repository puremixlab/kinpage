package localapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"windows/internal/store"
)

const testMobileOperation = "f6e595ad-286c-48f6-a1d9-1e8ec0d3c9d3"
const testMobileArticle = "ef62d160-8da1-41fb-b397-8b19c246086d"

func TestProtectedPublishWorkspace(t *testing.T) {
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	api := NewServer(Backend{OpenStore: func() (*store.Store, error) { return lib, nil }, WakePublications: func() {}})
	handler := api.buildHandler(root)
	request := func(authorized bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/v0/mobile/workspace", nil)
		if authorized {
			req.SetBasicAuth("Planet", "test-passcode")
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected cache policy: %v", rec.Header())
		}
		return rec
	}
	if rec := request(true); rec.Code != http.StatusForbidden {
		t.Fatalf("auth disabled: %d %s", rec.Code, rec.Body)
	}
	if _, err := SaveConfig(root, true, 8086, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	if rec := request(false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no credentials: %d %s", rec.Code, rec.Body)
	}
	rec := request(true)
	var workspace struct {
		DesktopID string              `json:"desktopId"`
		Version   int                 `json:"publishTasksVersion"`
		Sites     []store.PublishSite `json:"sites"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &workspace); rec.Code != http.StatusOK || err != nil ||
		workspace.Version != 1 || workspace.DesktopID == "" ||
		len(workspace.Sites) != 1 || workspace.Sites[0].ID != site.ID || !workspace.Sites[0].CanPublish {
		t.Fatalf("workspace: %d %s", rec.Code, rec.Body)
	}
}

func TestMobilePublishReceiptRecoveryOverTLS(t *testing.T) {
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveConfig(root, true, 8086, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	var live atomic.Pointer[store.Store]
	live.Store(lib)
	api := NewServer(Backend{OpenStore: func() (*store.Store, error) { return live.Load(), nil }, WakePublications: func() {}})
	handler := api.buildHandler(root)
	var dropped atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.Header.Get("X-Kinpage-Desktop-Id") == strings.ToLower(id) &&
			dropped.CompareAndSwap(false, true) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, r)
			if rec.Code != http.StatusAccepted {
				t.Errorf("before dropping receipt: %d %s", rec.Code, rec.Body)
			}
			panic(http.ErrAbortHandler)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	input, err := json.Marshal(store.MobilePublishRequest{
		SiteID: site.ID, ArticleID: testMobileArticle, Title: "Field notes", Content: "Write offline.\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, desktopID string, body []byte) (*http.Response, error) {
		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Close = true
		req.SetBasicAuth("Planet", "test-passcode")
		req.Header.Set("X-Kinpage-Desktop-Id", desktopID)
		req.Header.Set("Idempotency-Key", testMobileOperation)
		return server.Client().Do(req)
	}
	read := func(method, path, desktopID string, body []byte, code int, output any) {
		t.Helper()
		resp, err := do(method, path, desktopID, body)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != code {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("%s %s returned %d: %s", method, path, resp.StatusCode, raw)
		}
		if output != nil {
			if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
				t.Fatal(err)
			}
		}
	}
	const tasks = "/v0/mobile/publish-tasks"
	read(http.MethodPost, tasks, testMobileArticle, input, http.StatusPreconditionFailed, nil)
	resp, err := do(http.MethodPost, tasks, strings.ToLower(id), input)
	if err == nil {
		resp.Body.Close()
		t.Fatal("the initial receipt should have been lost")
	}
	accepted := lib.PublishJobs()
	if len(accepted) != 1 {
		t.Fatalf("accepted jobs: %+v", accepted)
	}
	reopened, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	live.Store(reopened)
	var receipt store.PublishTask
	read(http.MethodPost, tasks, id, input, http.StatusOK, &receipt)
	if receipt.TaskID != accepted[0].Task.TaskID || !strings.EqualFold(receipt.ArticleID, testMobileArticle) {
		t.Fatalf("replayed receipt: %+v", receipt)
	}
	job, _ := reopened.PublishJob(receipt.TaskID)
	job.Task.Status = store.PublishPublishing
	if err := reopened.UpdatePublishJob(&job); err != nil {
		t.Fatal(err)
	}
	var detail store.PublishTask
	read(http.MethodGet, tasks+"/"+strings.ToLower(receipt.TaskID), id, nil, http.StatusOK, &detail)
	if detail.TaskID != receipt.TaskID || detail.Status != store.PublishPublishing || detail.Version <= receipt.Version {
		t.Fatalf("reconnected progress: %+v", detail)
	}
	articles, err := reopened.ListArticles(site.ID)
	if err != nil || len(articles) != 1 || len(reopened.PublishJobs()) != 1 {
		t.Fatalf("duplicate admission: %+v, %v", articles, err)
	}
	desktop, err := reopened.AcceptDesktopPublication(site.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	var page struct{ Tasks []store.PublishTask }
	read(http.MethodGet, tasks+"?limit=50", id, nil, http.StatusOK, &page)
	if len(page.Tasks) != 2 || page.Tasks[0].TaskID != desktop.TaskID || page.Tasks[1].TaskID != receipt.TaskID {
		t.Fatalf("shared list: %+v", page.Tasks)
	}
}
