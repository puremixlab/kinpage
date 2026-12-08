package store

import (
	"testing"

	"windows/internal/feeds"
)

func TestSubscriptionRefreshBatchCommitsOneRevision(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	subs := make([]Subscription, 3)
	for i, url := range []string{"https://example.test/first", "https://example.test/second", "https://example.test/unfollowed"} {
		subs[i], err = db.SaveSubscription(url, feeds.Feed{Items: []feeds.Item{{ID: "post", Title: "Old"}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := db.RemoveSubscription(subs[2].URL); err != nil {
		t.Fatal(err)
	}
	if err := db.SetSubscriptionRead(subs[1].URL, subs[1].Feed.Items[0].Key, true); err != nil {
		t.Fatal(err)
	}
	revision := db.data.JournalRevision
	results, err := db.ApplySubscriptionRefreshes(t.Context(), []SubscriptionRefresh{
		{Previous: subs[0], Unchanged: true},
		{Previous: subs[1], Feed: feeds.Feed{Items: []feeds.Item{{ID: "post", Title: "Fresh"}}}},
		{Previous: subs[2], Unchanged: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if db.data.JournalRevision != revision+1 || results[2].URL != "" {
		t.Fatalf("wrong refresh commit revision or resurrected subscription: revision=%d, third=%s", db.data.JournalRevision, results[2].URL)
	}
	item := results[1].Feed.Items[0]
	if results[0].Feed.Items[0].Title != "Old" || item.Title != "Fresh" || !item.Read {
		t.Fatalf("refresh discarded cached content or local reading state: %+v", results[:2])
	}
}
