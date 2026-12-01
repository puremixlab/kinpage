package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDraftCustomSlugSaveAndPublish(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	site, err := s.CreateSite("Test Site", "")
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	// Reject invalid slug on draft save.
	if _, err := s.SaveDraftWithSlug(site.ID, "", "", "Title", "Body", "{}", "bad slug/1"); err == nil {
		t.Fatal("expected error for invalid draft slug")
	}

	// Save draft with custom slug (case normalized) and publish into new article.
	draft, err := s.SaveDraftWithSlug(site.ID, "", "", "My First Post", "Hello flowchart", "{}", "My-First-Post")
	if err != nil {
		t.Fatalf("SaveDraftWithSlug: %v", err)
	}
	if draft.Slug != "my-first-post" {
		t.Fatalf("draft.Slug = %q, want %q", draft.Slug, "my-first-post")
	}

	art, err := s.PublishDraft(site.ID, draft.ID, draft.Title, draft.Content)
	if err != nil {
		t.Fatalf("PublishDraft: %v", err)
	}
	if art.Slug != "my-first-post" {
		t.Fatalf("published article.Slug = %q, want %q", art.Slug, "my-first-post")
	}

	// Duplicate slug on another draft in the same site is rejected.
	if _, err := s.SaveDraftWithSlug(site.ID, "", "", "Second", "Body", "{}", "my-first-post"); err == nil {
		t.Fatal("expected duplicate slug error in same site")
	}

	// Editing the existing article inherits its slug and allows updating it on publish.
	editDraft, err := s.SaveDraft(site.ID, "", art.ID, art.Title, "Updated body")
	if err != nil {
		t.Fatalf("SaveDraft for existing article: %v", err)
	}
	if editDraft.Slug != "my-first-post" {
		t.Fatalf("inherited editDraft.Slug = %q, want %q", editDraft.Slug, "my-first-post")
	}
	editDraft, err = s.SaveDraftWithSlug(site.ID, editDraft.ID, art.ID, art.Title, "Updated body", "{}", "renamed-post")
	if err != nil {
		t.Fatalf("SaveDraftWithSlug update: %v", err)
	}
	updated, err := s.PublishDraft(site.ID, editDraft.ID, editDraft.Title, editDraft.Content)
	if err != nil {
		t.Fatalf("PublishDraft update: %v", err)
	}
	if updated.Slug != "renamed-post" {
		t.Fatalf("updated article.Slug = %q, want %q", updated.Slug, "renamed-post")
	}
}

func TestListArticlesReverseChronologicalWithPinnedFirst(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	site, err := s.CreateSite("Timeline Site", "")
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	createPost := func(title, body string) Article {
		t.Helper()
		d, err := s.SaveDraft(site.ID, "", "", title, body)
		if err != nil {
			t.Fatalf("save draft %s: %v", title, err)
		}
		art, err := s.PublishDraft(site.ID, d.ID, title, body)
		if err != nil {
			t.Fatalf("publish draft %s: %v", title, err)
		}
		return art
	}
	a1 := createPost("Oldest", "body 1")
	a2 := createPost("Middle", "body 2")
	a3 := createPost("Newest", "body 3")

	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	s.mu.Lock()
	for i := range s.data.Articles {
		switch s.data.Articles[i].ID {
		case a1.ID:
			s.data.Articles[i].Created = base
		case a2.ID:
			s.data.Articles[i].Created = base.Add(time.Hour)
		case a3.ID:
			s.data.Articles[i].Created = base.Add(2 * time.Hour)
		}
	}
	s.mu.Unlock()

	list, err := s.ListArticles(site.ID)
	if err != nil {
		t.Fatalf("ListArticles: %v", err)
	}
	if len(list) != 3 || list[0].ID != a3.ID || list[1].ID != a2.ID || list[2].ID != a1.ID {
		t.Fatalf("order without pin = [%s, %s, %s], want [%s, %s, %s]",
			list[0].Title, list[1].Title, list[2].Title, a3.Title, a2.Title, a1.Title)
	}

	// Pinning the oldest article places it first while keeping remaining articles newest-first.
	pinnedAt := base.Add(3 * time.Hour)
	s.mu.Lock()
	for i := range s.data.Articles {
		if s.data.Articles[i].ID == a1.ID {
			s.data.Articles[i].Pinned = &pinnedAt
		}
	}
	s.mu.Unlock()

	list, err = s.ListArticles(site.ID)
	if err != nil {
		t.Fatalf("ListArticles pinned: %v", err)
	}
	if len(list) != 3 || list[0].ID != a1.ID || list[1].ID != a3.ID || list[2].ID != a2.ID {
		t.Fatalf("order with pin = [%s, %s, %s], want [%s, %s, %s]",
			list[0].Title, list[1].Title, list[2].Title, a1.Title, a3.Title, a2.Title)
	}
}
