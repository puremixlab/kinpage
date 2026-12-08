package main

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"windows/internal/feeds"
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
	subs, err := l.Subscriptions()
	if err != nil {
		log.Printf("automatic subscription refresh: %v", err)
		return
	}
	staleBefore := now.Add(-subscriptionRefreshInterval)
	present := make(map[string]bool, len(subs))
	var due []string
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
		if now.Before(retry.at) {
			continue
		}
		due = append(due, sub.URL)
	}
	type refreshResult struct {
		icon feeds.IconLoader
		err  error
	}
	results := make([]refreshResult, len(due))
	runSubscriptionWorkers(ctx, len(due), func(i int) {
		update, err := l.follow(ctx, due[i], true, staleBefore)
		results[i].err = err
		if err == nil && update.Subscription.Feed.IconPNG == "" {
			results[i].icon = update.FinishIcon
		}
	})
	var icons []feeds.IconLoader
	dirty := false
	for i, result := range results {
		address := due[i]
		retry := retries[address]
		switch {
		case ctx.Err() != nil:
			return
		case errors.Is(result.err, errSubscriptionMissing) || errors.Is(result.err, errSubscriptionNotDue):
			delete(retries, address)
			continue
		case result.err != nil:
			delay := min(max(retry.delay*2, subscriptionRefreshInterval), subscriptionMaxBackoff)
			retries[address] = subscriptionRetry{delay: delay, at: now.Add(delay)}
		default:
			delete(retries, address)
			if result.icon != nil {
				icons = append(icons, result.icon)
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
