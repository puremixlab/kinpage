package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"windows/internal/publicgateway"
	"windows/internal/publisher"
	"windows/internal/services"
	"windows/internal/store"
)

const (
	queueTestCID  = "bafybeihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	queueTestIPNS = "k51qzi5uqu5dlvj2baxnqndepeb86cbk3ng7n3i46uzyxzyqj2xjonzllnv0v8"
)

func TestPublicationWorkerResumesHostingWithoutRepublishing(t *testing.T) {
	const articleURL = "https://ethna.me/ipns/" + queueTestIPNS + "/Field-Notes/"
	dir := t.TempDir()
	lib, site, task := queueTestPublication(t, dir)
	queue := publicationQueue{
		lib: lib,
		publish: func(_ context.Context, job store.PublishJob) (publisher.Result, error) {
			if job.Task.TaskID != task.TaskID {
				t.Fatalf("started task %q, want %q", job.Task.TaskID, task.TaskID)
			}
			return publisher.Result{
				CID: queueTestCID, IPNS: queueTestIPNS, KinpinConfigured: true, ArticlePath: "Field-Notes/",
			}, nil
		},
		gateway: func() string { return publicgateway.Default },
	}
	job, ok := lib.NextPublishJob()
	if !ok {
		t.Fatal("task disappeared before execution")
	}
	if err := queue.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	if got := job.Task; got.Status != store.PublishVerifying || got.Result == nil || got.Result.CID != queueTestCID ||
		got.Result.Hosted != nil || got.Result.ArticleURL != articleURL {
		t.Fatalf("hosting checkpoint: %+v", got)
	}
	// Older versions persisted a CID URL while the task was waiting for verification.
	job.Task.Result.ArticleURL = "https://ethna.me/ipfs/" + queueTestCID + "/Field-Notes/"
	if err := lib.UpdatePublishJob(&job); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	queue.lib = reopened
	queue.publish = func(context.Context, store.PublishJob) (publisher.Result, error) {
		t.Fatal("a verifying task must resume without publishing again")
		return publisher.Result{}, nil
	}
	snapshots := 0
	queue.verifyEvery = time.Millisecond
	queue.kinpinStatus = func(_ context.Context, siteID string) (services.KinpinSite, error) {
		if siteID != site.ID {
			t.Fatalf("verifying wrong site: %q", siteID)
		}
		snapshots++
		before, _ := reopened.PublishJob(task.TaskID)
		if before.Task.Status != store.PublishVerifying || before.Task.Result.Hosted != nil {
			t.Fatalf("recorded hosting too early: %+v", before.Task)
		}
		cid := queueTestCID
		if snapshots == 1 {
			cid = "bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi"
		}
		return services.KinpinSite{URL: "https://site.example.org/", Current: &services.KinpinSnapshot{
			Path: "/ipfs/" + cid, VerifiedAt: "2026-12-02T02:00:01Z", URL: "https://snapshot.example.org/",
		}}, nil
	}
	job, ok = reopened.NextPublishJob()
	if !ok {
		t.Fatal("lost verifying checkpoint after restart")
	}
	if err := queue.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	if got := job.Task; snapshots != 2 || got.TaskID != task.TaskID || got.Status != store.PublishCompleted ||
		got.Result == nil || got.Result.Hosted == nil || got.Result.Hosted.CID != queueTestCID || got.Result.ArticleURL != articleURL {
		t.Fatalf("completed task: %+v, result %+v, snapshots=%d", got, got.Result, snapshots)
	}
}

func TestPublicationWorkerLeavesInterruptedJobPending(t *testing.T) {
	lib, _, task := queueTestPublication(t, t.TempDir())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	queue := publicationQueue{
		lib: lib,
		publish: func(_ context.Context, _ store.PublishJob) (publisher.Result, error) {
			cancel()
			return publisher.Result{}, context.Canceled
		},
	}
	job, _ := lib.NextPublishJob()
	if err := queue.advance(ctx, &job); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled publish: %v", err)
	}
	job, ok := lib.NextPublishJob()
	if !ok || job.Task.TaskID != task.TaskID || job.Task.Status != store.PublishPublishing {
		t.Fatalf("interrupted job: %+v", job.Task)
	}
}

func TestPublicationPipelineRejectsChangedQueuedMobileArticle(t *testing.T) {
	lib, site, task := queueTestPublication(t, t.TempDir())
	if _, err := lib.SaveArticle(site.ID, task.ArticleID, "Changed on desktop", "Different body"); err != nil {
		t.Fatal(err)
	}
	job, _ := lib.NextPublishJob()
	if _, err := (&Library{}).prepareSitePublication(t.Context(), lib, site.ID, &job); !errors.Is(err, store.ErrPublishConflict) {
		t.Fatalf("changed article reached publication: %v", err)
	}
}

func queueTestPublication(t *testing.T, dir string) (*store.Store, store.Site, store.PublishTask) {
	t.Helper()
	lib, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Field Notes", "")
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	task, _, err := lib.AcceptMobilePublication(id, "f6e595ad-286c-48f6-a1d9-1e8ec0d3c9d3", store.MobilePublishRequest{
		SiteID: site.ID, ArticleID: "ef62d160-8da1-41fb-b397-8b19c246086d", Title: "Field Notes", Content: "Hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	return lib, site, task
}
