package store

import (
	"testing"
)

func TestArticleTrashRestoreAndPermanentDelete(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	site, err := s.CreateSite("Test Site", "About")
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	draft, err := s.SaveDraft(site.ID, "", "", "Trashed Post", "Body with ![img](photo.png)")
	if err != nil {
		t.Fatalf("save draft: %v", err)
	}
	art, err := s.PublishDraft(site.ID, draft.ID, draft.Title, draft.Content)
	if err != nil {
		t.Fatalf("publish draft: %v", err)
	}
	art, err = s.AddAttachment(site.ID, art.ID, "photo.png")
	if err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	if art.ContentRevision == 0 {
		t.Fatal("expected non-zero ContentRevision on published article")
	}

	if err := s.DeleteArticle(site.ID, art.ID); err != nil {
		t.Fatalf("delete article: %v", err)
	}

	// Hidden from active site list, publication snapshot, dashboard, and search.
	live, err := s.ListArticles(site.ID)
	if err != nil || len(live) != 0 {
		t.Fatalf("expected 0 active articles after trash, got %d (err=%v)", len(live), err)
	}
	_, snapArts, _, err := s.PublicationSnapshot(site.ID)
	if err != nil || len(snapArts) != 0 {
		t.Fatalf("expected 0 snapshot articles after trash, got %d (err=%v)", len(snapArts), err)
	}
	if dash := s.Dashboard(); dash.ArticleCount != 0 {
		t.Fatalf("expected dashboard articleCount=0, got %d", dash.ArticleCount)
	}
	if results, err := s.SearchArticles("Trashed Post"); err != nil || len(results) != 0 {
		t.Fatalf("expected trashed article excluded from search, got %d (err=%v)", len(results), err)
	}

	// Present in Trash and attachments remain protected.
	removed, err := s.RemovedArticles()
	if err != nil || len(removed) != 1 || removed[0].ID != art.ID {
		t.Fatalf("expected 1 trashed article, got %+v (err=%v)", removed, err)
	}
	if refs := s.ArticleFileReferences(); len(refs) != 1 || refs[0].Name != "photo.png" {
		t.Fatalf("expected trashed article attachment protected, got %+v", refs)
	}

	// Restore brings article and attachments back and removes it from Trash.
	restored, err := s.RestoreArticle(site.ID, art.ID)
	if err != nil {
		t.Fatalf("restore article: %v", err)
	}
	if restored.Removed || restored.Content != art.Content || len(restored.Attachments) != 1 || restored.Attachments[0] != "photo.png" {
		t.Fatalf("restored article lost data: %+v", restored)
	}
	if live, _ = s.ListArticles(site.ID); len(live) != 1 {
		t.Fatalf("expected 1 active article after restore, got %d", len(live))
	}
	if removed, _ = s.RemovedArticles(); len(removed) != 0 {
		t.Fatalf("expected empty trash after restore, got %d", len(removed))
	}

	// Move to trash again and permanently delete: record removed, attachment cleanup queued.
	if err := s.DeleteArticle(site.ID, art.ID); err != nil {
		t.Fatalf("second delete: %v", err)
	}
	if err := s.PermanentlyDeleteArticle(site.ID, art.ID); err != nil {
		t.Fatalf("permanent delete: %v", err)
	}
	if removed, _ = s.RemovedArticles(); len(removed) != 0 {
		t.Fatalf("expected empty trash after permanent delete, got %d", len(removed))
	}
	if pending := s.PendingArticleCleanup(); len(pending) != 1 || pending[0].Name != "photo.png" {
		t.Fatalf("expected attachment cleanup queued after permanent delete, got %+v", pending)
	}
}
