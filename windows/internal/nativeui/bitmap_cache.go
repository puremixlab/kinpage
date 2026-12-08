package nativeui

import "container/list"

// The caller serializes access to this cache.
type bitmapLRU[K comparable, V any] struct {
	order   list.List
	entries map[K]*list.Element
}

type bitmapEntry[K comparable, V any] struct {
	key   K
	value V
}

func (c *bitmapLRU[K, V]) get(key K) (V, bool) {
	if elem := c.entries[key]; elem != nil {
		c.order.MoveToFront(elem)
		return elem.Value.(bitmapEntry[K, V]).value, true
	}
	var zero V
	return zero, false
}

func (c *bitmapLRU[K, V]) put(key K, value V, limit int) {
	entry := bitmapEntry[K, V]{key, value}
	if elem := c.entries[key]; elem != nil {
		elem.Value = entry
		c.order.MoveToFront(elem)
		return
	}
	if c.entries == nil {
		c.entries = make(map[K]*list.Element)
	}
	c.entries[key] = c.order.PushFront(entry)
	if c.order.Len() > limit {
		last := c.order.Back()
		delete(c.entries, last.Value.(bitmapEntry[K, V]).key)
		c.order.Remove(last)
	}
}
