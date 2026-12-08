package buildcache

import (
	"container/list"
	"sync"
)

type renderedKey struct {
	root string
	hash string
}

type renderedFile struct {
	key  renderedKey
	text string
}

var rendered = struct {
	sync.Mutex
	entries map[renderedKey]*list.Element
	order   list.List
	bytes   int
}{entries: make(map[renderedKey]*list.Element)}

// RenderedText retains rendered pages and Markdown in memory. A small text
// file costs less to emit directly than to restore a disk cache object.
func (c *Cache) RenderedText(hash string, generate func() (string, error)) (string, error) {
	if c == nil || hash == "" {
		return generate()
	}
	key := renderedKey{root: c.dir, hash: hash}
	rendered.Lock()
	if entry := rendered.entries[key]; entry != nil {
		rendered.order.MoveToFront(entry)
		text := entry.Value.(renderedFile).text
		rendered.Unlock()
		return text, nil
	}
	rendered.Unlock()

	const maxBytes = 32 << 20
	const maxEntries = 4096
	text, err := generate()
	if err != nil || len(text) > maxBytes/4 {
		return text, err
	}
	rendered.Lock()
	defer rendered.Unlock()
	if existing := rendered.entries[key]; existing != nil {
		rendered.order.MoveToFront(existing)
		return text, nil
	}
	rendered.entries[key] = rendered.order.PushFront(renderedFile{key: key, text: text})
	rendered.bytes += len(text)
	for rendered.bytes > maxBytes || rendered.order.Len() > maxEntries {
		last := rendered.order.Back()
		file := last.Value.(renderedFile)
		delete(rendered.entries, file.key)
		rendered.order.Remove(last)
		rendered.bytes -= len(file.text)
	}
	return text, nil
}
