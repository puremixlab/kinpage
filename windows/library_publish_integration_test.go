package main

import (
	"context"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"windows/internal/localapi"
	"windows/internal/publisher"
	"windows/internal/store"
)

func TestMobileClientSharedPublishIntegration(t *testing.T) {
	mobileDir := os.Getenv("KINPAGE_MOBILE_CLIENT_DIR")
	if mobileDir == "" {
		t.Skip("set KINPAGE_MOBILE_CLIENT_DIR to the companion mobile checkout")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	dir := t.TempDir()
	root := filepath.Join(dir, "desktop")
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Field Notes", "")
	if err != nil {
		t.Fatal(err)
	}

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	if _, err := localapi.SaveConfig(root, true, port, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	openDesktop := func(s *store.Store) *Library {
		t.Helper()
		l := &Library{publicationWake: make(chan struct{}, 1)}
		l.once.Do(func() { l.store = s })
		if err := l.ensureAPIServer().Sync(root); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(l.closeAPIServer)
		return l
	}
	desktop := openDesktop(lib)
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{
		Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
	})
	var dropped atomic.Bool
	https := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/v0/mobile/publish-tasks" && dropped.CompareAndSwap(false, true) {
			rec := httptest.NewRecorder()
			proxy.ServeHTTP(rec, r)
			if rec.Code != http.StatusAccepted {
				t.Errorf("expected a committed acceptance before disconnecting: %d %s", rec.Code, rec.Body)
			}
			panic(http.ErrAbortHandler)
		}
		proxy.ServeHTTP(w, r)
	}))
	defer https.Close()
	cert := filepath.Join(dir, "test-ca.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: https.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	runClient := func(phase, taskID, desktopTaskID string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "node", filepath.Join("testdata", "mobile-publish-client.mjs"),
			phase, mobileDir, https.URL, filepath.Join(dir, "mobile.db"), site.ID, taskID, desktopTaskID)
		cmd.Env = append(os.Environ(), "NODE_EXTRA_CA_CERTS="+cert)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("mobile client %s: %v\n%s", phase, err, output)
		}
	}
	runClient("drop", "", "")
	jobs := lib.PublishJobs()
	if len(jobs) != 1 || jobs[0].Task.Status != store.PublishAccepted {
		t.Fatalf("before restart: %+v", jobs)
	}
	taskID := jobs[0].Task.TaskID

	desktop.closeAPIServer()
	lib, err = store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	desktop = openDesktop(lib)
	started := make(chan struct{})
	allowCompletion := make(chan struct{})
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	defer func() {
		stopWorker()
		<-workerDone
	}()
	queue := publicationQueue{
		lib: lib,
		publish: func(ctx context.Context, job store.PublishJob) (publisher.Result, error) {
			if job.Task.Source == store.PublishMobile {
				publisher.ReportStage(ctx, publisher.StagePublishingIPNS)
				close(started)
				select {
				case <-ctx.Done():
					return publisher.Result{}, ctx.Err()
				case <-allowCompletion:
				}
			}
			return publisher.Result{CID: queueTestCID, ArticlePath: "field-notes/"}, nil
		},
	}
	go func() {
		defer close(workerDone)
		queue.run(workerCtx, desktop.publicationWake)
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("the restarted desktop did not pick up the persisted mobile job")
	}
	runClient("replay", taskID, "")
	articles, err := lib.ListArticles(site.ID)
	if err != nil || len(articles) != 1 || len(lib.PublishJobs()) != 1 {
		t.Fatalf("after replay: %d articles, %d tasks, %v", len(articles), len(lib.PublishJobs()), err)
	}
	t.Logf("After receipt loss and reopening both stores: 1 article, 1 task (%s)", taskID)
	desktopTask, err := desktop.EnqueueSitePublication(site.ID, "")
	if err != nil || desktopTask.Status != store.PublishAccepted {
		t.Fatalf("desktop did not queue behind the mobile job: %+v %v", desktopTask, err)
	}
	close(allowCompletion)
	runClient("complete", taskID, desktopTask.TaskID)
	articles, err = lib.ListArticles(site.ID)
	if err != nil || len(articles) != 1 || len(lib.PublishJobs()) != 2 {
		t.Fatalf("with the intentional desktop job: %d articles, %d tasks, %v", len(articles), len(lib.PublishJobs()), err)
	}
}
