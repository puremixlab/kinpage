package main

import (
	"context"
	"testing"

	"github.com/egoist/mygo"
)

func TestMobilePublicationRetryChecksSnapshotBeforeStartingIPFS(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	lib := &Library{}
	s, err := lib.open()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetIPFSDisabled(true); err != nil {
		t.Fatal(err)
	}
	site, err := s.CreateSite("Phone journal", "")
	if err != nil {
		t.Fatal(err)
	}
	article, err := s.SaveMobileArticle(site.ID, "ed6026b3-1162-43ea-ae33-e2e011bd7ddb", "Field notes", "A walk.")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, _, _, err := s.PublicationSnapshot(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetPublishedRevision(site.ID, "test-ipns", "test-cid", snapshot.ContentRevision); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	result, err := lib.publishSite(ctx, site.ID, &article)
	if err != nil || result.CID != "test-cid" || result.IPNS != "test-ipns" || result.Revision != snapshot.ContentRevision {
		t.Fatalf("retry a published revision with IPFS offline: %+v, %v", result, err)
	}
	stale := article
	stale.Content = "A different draft."
	if result, err := lib.publishSite(ctx, site.ID, &stale); err == nil || result.CID != "" {
		t.Fatalf("reused a receipt for different content: %+v, %v", result, err)
	}
	if _, err := s.UpdateSite(site.ID, "Updated journal", ""); err != nil {
		t.Fatal(err)
	}
	if result, err := lib.publishSite(ctx, site.ID, &article); err == nil || result.CID != "" {
		t.Fatalf("reused a receipt from an older site revision: %+v, %v", result, err)
	}
}
