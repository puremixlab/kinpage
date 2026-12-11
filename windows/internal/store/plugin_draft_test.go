package store

import "testing"

func TestPluginDraftRetryPreservesEditsAndSite(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	one, err := s.CreateSite("One", "")
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.CreateSite("Two", "")
	if err != nil {
		t.Fatal(err)
	}
	const origin = "kinpage.idea-inbox:test-idea"
	draft, err := s.SavePluginDraft(one.ID, origin, "Idea", "Seed")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveDraft(one.ID, draft.ID, "", "Edited", "My own writing"); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := s.SavePluginDraft(one.ID, origin, "Idea", "Seed")
	if err != nil || retry.ID != draft.ID || retry.Content != "My own writing" {
		t.Fatalf("retry = %+v, %v", retry, err)
	}
	other, err := s.SavePluginDraft(two.ID, origin, "Idea", "Seed")
	if err != nil || other.ID == draft.ID || other.SiteID != two.ID {
		t.Fatalf("other site = %+v, %v", other, err)
	}
}
