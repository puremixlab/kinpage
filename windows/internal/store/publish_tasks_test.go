package store

import (
	"errors"
	"sync"
	"testing"
)

const mobileOperation = "f6e595ad-286c-48f6-a1d9-1e8ec0d3c9d3"
const mobileArticle = "ef62d160-8da1-41fb-b397-8b19c246086d"

func TestMobilePublicationAdmissionSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	s := openTestStore(t, dir)
	site, err := s.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := s.PublishWorkspace()
	if err != nil || id == "" {
		t.Fatalf("workspace: %q %v", id, err)
	}
	input := MobilePublishRequest{SiteID: site.ID, ArticleID: mobileArticle, Title: "Field notes", Content: "Write offline.\n"}
	task, created, err := s.AcceptMobilePublication(id, mobileOperation, input)
	if err != nil || !created || task.Source != PublishMobile || task.Status != PublishAccepted || task.Version != 1 {
		t.Fatalf("accept: %+v %v %v", task, created, err)
	}
	reopened := openTestStore(t, dir)
	newID, _, err := reopened.PublishWorkspace()
	if err != nil || newID != id {
		t.Fatalf("desktop identity changed: %q %v", newID, err)
	}
	if _, err := reopened.SetSiteArchived(site.ID, true); err != nil {
		t.Fatal(err)
	}
	retry, created, err := reopened.AcceptMobilePublication(newID, mobileOperation, input)
	if err != nil || created || retry.TaskID != task.TaskID || retry.ArticleID != task.ArticleID {
		t.Fatalf("retry: %+v %v %v", retry, created, err)
	}
	articles, err := reopened.ListArticles(site.ID)
	if err != nil || len(articles) != 1 || articles[0].ID != task.ArticleID || articles[0].Content != input.Content {
		t.Fatalf("stored articles: %+v %v", articles, err)
	}
	if tasks := reopened.PublishJobs(); len(tasks) != 1 {
		t.Fatalf("stored tasks: %+v", tasks)
	}
	input.Content = "Different draft"
	if _, _, err := reopened.AcceptMobilePublication(id, mobileOperation, input); !errors.Is(err, ErrPublishConflict) {
		t.Fatalf("operation key with different content: %v", err)
	}
	input.ArticleID = "099dfb5a-88b3-4836-944a-a63bf734e9de"
	if _, _, err := reopened.AcceptMobilePublication(id, input.ArticleID, input); !errors.Is(err, ErrPublishSiteUnavailable) {
		t.Fatalf("new operation for archived site: %v", err)
	}
}

func TestMobilePublicationConcurrentRetriesHaveOneArticleAndTask(t *testing.T) {
	s := openTestStore(t, t.TempDir())
	site, err := s.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := s.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	input := MobilePublishRequest{SiteID: site.ID, ArticleID: mobileArticle, Title: "Field notes", Content: "Only one."}
	var group sync.WaitGroup
	replies := make(chan string, 8)
	for range cap(replies) {
		group.Go(func() {
			task, _, err := s.AcceptMobilePublication(id, mobileOperation, input)
			if err != nil {
				t.Errorf("concurrent accept: %v", err)
				return
			}
			replies <- task.TaskID
		})
	}
	group.Wait()
	close(replies)
	jobs := s.PublishJobs()
	articles, err := s.ListArticles(site.ID)
	if err != nil || len(jobs) != 1 || len(articles) != 1 {
		t.Fatalf("%d jobs, %d articles, %v", len(jobs), len(articles), err)
	}
	for taskID := range replies {
		if taskID != jobs[0].Task.TaskID {
			t.Fatalf("retry returned task %q, expected %q", taskID, jobs[0].Task.TaskID)
		}
	}
}

func TestPublicationJobsPersistProgressAndKeepOneQueue(t *testing.T) {
	dir := t.TempDir()
	s := openTestStore(t, dir)
	site, err := s.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.AcceptDesktopPublication(site.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := s.AcceptMobilePublication(first.DesktopID, mobileOperation,
		MobilePublishRequest{SiteID: site.ID, ArticleID: mobileArticle, Title: "Field notes", Content: "Hello"})
	if err != nil {
		t.Fatal(err)
	}
	job, ok := s.NextPublishJob()
	if !ok || job.Task.TaskID != first.TaskID {
		t.Fatalf("first task: %+v", job.Task)
	}
	job.Task.Status = PublishPublishing
	if err = s.UpdatePublishJob(&job); err != nil {
		t.Fatal(err)
	}
	s = openTestStore(t, dir)
	job, ok = s.NextPublishJob()
	if !ok || job.Task.TaskID != first.TaskID || job.Task.Status != PublishPublishing || job.Task.Version != 2 {
		t.Fatalf("restored task: %+v", job.Task)
	}
	job.Task.Status = PublishCompleted
	if err = s.UpdatePublishJob(&job); err != nil {
		t.Fatal(err)
	}
	job, ok = s.NextPublishJob()
	if !ok || job.Task.TaskID != second.TaskID {
		t.Fatalf("expected queued mobile task, got %+v", job.Task)
	}
}

func openTestStore(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
