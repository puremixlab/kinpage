package nativeui

import (
	"time"

	"windows/internal/store"
)

type subscriptionStats struct {
	unread      int
	starred     int
	unreadByURL map[string]int
	dates       map[string]time.Time
	byDay       map[int]int
}

func localDateKey(t time.Time) int {
	y, m, d := t.In(time.Local).Date()
	return y*10000 + int(m)*100 + d
}

func (a *App) subscriptionStats() *subscriptionStats {
	if a.subStats != nil {
		return a.subStats
	}
	stats := &subscriptionStats{
		unreadByURL: make(map[string]int, len(a.subscriptions)),
		dates:       make(map[string]time.Time),
		byDay:       make(map[int]int),
	}
	for _, sub := range a.subscriptions {
		for _, item := range sub.Feed.Items {
			if !item.Read {
				stats.unread++
				stats.unreadByURL[sub.URL]++
			}
			if item.Starred {
				stats.starred++
			}
			date, seen := stats.dates[item.Published]
			if !seen {
				date, _ = parseFeedDate(item.Published, time.Local)
				stats.dates[item.Published] = date
			}
			if !date.IsZero() {
				stats.byDay[localDateKey(date)]++
			}
		}
	}
	a.subStats = stats
	return stats
}

type subscriptionListKey struct {
	mode     viewMode
	filter   listFilterKind
	starType int
	address  string
	query    string
	day      int
}

type subscriptionList struct {
	key     subscriptionListKey
	items   []subItemEntry
	rowKeys []subscriptionRowKey
	unread  int
}

type subscriptionRowKey struct {
	address string
	item    string
	repeat  int
}

type subscriptionReader struct {
	address  string
	itemKey  string
	baseURL  string
	markdown string
}

func (a *App) subscriptionReaderContent(entry subItemEntry, baseURL string) string {
	if reader := a.subReader; reader != nil && reader.address == entry.subURL && reader.itemKey == entry.effective && reader.baseURL == baseURL {
		return reader.markdown
	}
	markdown := buildSubscriptionMarkdown(subscriptionExcerptSource(entry.item), entry.item, baseURL)
	a.subReader = &subscriptionReader{address: entry.subURL, itemKey: entry.effective, baseURL: baseURL, markdown: markdown}
	return markdown
}

func (a *App) setSubscriptionRead(address, key string, read bool) error {
	if err := a.backend.SetSubscriptionRead(address, key, read); err != nil {
		return err
	}
	stats := a.subscriptionStats()
	for _, sub := range a.subscriptions {
		if sub.URL != address {
			continue
		}
		for i := range sub.Feed.Items {
			item := &sub.Feed.Items[i]
			if feedItemKey(*item) != key {
				continue
			}
			if item.Read != read {
				delta := 1
				if read {
					delta = -1
				}
				item.Read = read
				stats.unread += delta
				stats.unreadByURL[address] += delta
				a.subList = nil
			}
			return nil
		}
	}
	return nil
}

func (a *App) setSubscriptionStar(address, key string, starred bool, starType int) error {
	if err := a.backend.SetSubscriptionStar(address, key, starred, starType); err != nil {
		return err
	}
	stats := a.subscriptionStats()
	for _, sub := range a.subscriptions {
		if sub.URL != address {
			continue
		}
		for i := range sub.Feed.Items {
			item := &sub.Feed.Items[i]
			if feedItemKey(*item) != key {
				continue
			}
			if item.Starred != starred {
				if starred {
					stats.starred++
				} else {
					stats.starred--
				}
			}
			if !starred {
				starType = store.StarTypeDefault
			}
			item.Starred, item.StarType = starred, starType
			a.subList = nil
			return nil
		}
	}
	return nil
}
