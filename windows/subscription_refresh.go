package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"windows/internal/feeds"
	"windows/internal/offline"
	"windows/internal/store"
)

const (
	subscriptionRefreshInterval = 15 * time.Minute
	subscriptionMaxBackoff      = 2 * time.Hour
	subscriptionRefreshWorkers  = 8
)

type subscriptionRetry struct {
	delay time.Duration
	at    time.Time
}

func (l *Library) maintainSubscriptions(ctx context.Context, changed func()) {
	retries := make(map[string]subscriptionRetry)
	ticker := time.NewTicker(subscriptionRefreshInterval)
	defer ticker.Stop()
	for {
		l.refreshDueSubscriptions(ctx, time.Now(), retries, changed)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (l *Library) refreshDueSubscriptions(ctx context.Context, now time.Time, retries map[string]subscriptionRetry, changed func()) {
	s, err := l.open()
	if err != nil {
		log.Printf("automatic subscription refresh: %v", err)
		return
	}
	subs, err := s.ListSubscriptions()
	if err != nil {
		log.Printf("automatic subscription refresh: %v", err)
		return
	}
	staleBefore := now.Add(-subscriptionRefreshInterval)
	present := make(map[string]bool, len(subs))
	var due []store.Subscription
	for _, sub := range subs {
		if ctx.Err() != nil {
			return
		}
		present[sub.URL] = true
		if sub.LastUpdated != nil && sub.LastUpdated.After(staleBefore) {
			delete(retries, sub.URL)
			continue
		}
		retry := retries[sub.URL]
		if now.Before(retry.at) || (!isHTTPAddress(sub.URL) && s.IPFSDisabled()) {
			continue
		}
		due = append(due, sub)
	}
	refreshes := make([]store.SubscriptionRefresh, len(due))
	iconLoaders := make([]feeds.IconLoader, len(due))
	runSubscriptionWorkers(ctx, len(due), func(i int) {
		sub := due[i]
		web := isHTTPAddress(sub.URL)
		if !web {
			l.publicMu.Lock()
			_, _, err := l.ensureNode(true)
			l.publicMu.Unlock()
			if err != nil {
				refreshes[i] = store.SubscriptionRefresh{Previous: sub, Error: err}
				return
			}
		}
		refreshes[i], iconLoaders[i] = l.fetchSubscription(ctx, sub.URL, sub, web)
	})
	results, err := l.applyRefreshBatch(ctx, s, refreshes)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("automatic subscription commit: %v", err)
		}
		return
	}
	var icons []feeds.IconLoader
	dirty := false
	for i, result := range results {
		address := due[i].URL
		retry := retries[address]
		switch {
		case ctx.Err() != nil:
			return
		case result.URL == "":
			delete(retries, address)
			continue
		case refreshes[i].Error != nil:
			delay := min(max(retry.delay*2, subscriptionRefreshInterval), subscriptionMaxBackoff)
			retries[address] = subscriptionRetry{delay: delay, at: now.Add(delay)}
		default:
			delete(retries, address)
			if iconLoaders[i] != nil && result.Feed.IconPNG == "" {
				icons = append(icons, subscriptionUpdate(s, result, iconLoaders[i]).FinishIcon)
			}
		}
		dirty = true
	}
	for address := range retries {
		if !present[address] {
			delete(retries, address)
		}
	}
	if dirty {
		changed()
	}
	// Load missing avatars after the feed content for all due sources is saved.
	loaded := make([]bool, len(icons))
	runSubscriptionWorkers(ctx, len(icons), func(i int) { loaded[i] = icons[i](ctx) != "" })
	for _, loadedIcon := range loaded {
		if loadedIcon {
			changed()
			break
		}
	}
}

func (l *Library) applyRefreshBatch(ctx context.Context, s *store.Store, refreshes []store.SubscriptionRefresh) ([]store.Subscription, error) {
	if len(refreshes) == 0 || ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var pinned []int
	for i, refresh := range refreshes {
		if refresh.Error == nil && !refresh.Unchanged && refresh.Previous.OfflinePinned && isHTTPAddress(refresh.Previous.URL) {
			pinned = append(pinned, i)
		}
	}
	if len(pinned) == 0 {
		return s.ApplySubscriptionRefreshes(ctx, refreshes)
	}
	// Keep staged media alive through the commit, preventing concurrent cleanup
	// from collecting snapshots that have no library references yet.
	l.feedSnapshots.RLock()
	defer l.feedSnapshots.RUnlock()
	root, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	runSubscriptionWorkers(ctx, len(pinned), func(i int) {
		refresh := &refreshes[pinned[i]]
		old := refresh.Previous
		refresh.Feed, refresh.Snapshot, refresh.Error = offline.PinWithPreviousContext(ctx, root, old.URL, refresh.Feed, old.Feed)
	})
	results, err := s.ApplySubscriptionRefreshes(ctx, refreshes)
	for _, i := range pinned {
		if snapshot := refreshes[i].Snapshot; snapshot != "" &&
			(err != nil || results[i].OfflineSnapshot != snapshot) {
			_ = offline.Discard(root, snapshot)
		}
	}
	return results, err
}

func runSubscriptionWorkers(ctx context.Context, count int, work func(int)) {
	jobs := make(chan int, count)
	for i := range count {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range min(count, subscriptionRefreshWorkers) {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				work(i)
			}
		})
	}
	wg.Wait()
}
