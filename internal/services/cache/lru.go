package cache

import (
	"container/list"
	"sonarrproxy/internal/services/tvdb"
	"sync"
)

type lruEntry struct {
	id   int
	data tvdb.TVDBSeriesExtended
}

type LRUCache struct {
	capacity int
	mu       sync.Mutex
	items    map[int]*list.Element
	order    *list.List
}

func NewLRU(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		items:    make(map[int]*list.Element),
		order:    list.New(),
	}
}

func (l *LRUCache) Get(id int) (*tvdb.TVDBSeriesExtended, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if el, ok := l.items[id]; ok {
		l.order.MoveToFront(el)
		return &el.Value.(*lruEntry).data, true
	}

	return nil, false
}

func (l *LRUCache) Set(id int, data tvdb.TVDBSeriesExtended) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if el, ok := l.items[id]; ok {
		el.Value.(*lruEntry).data = data
		l.order.MoveToFront(el)
		return
	}

	el := l.order.PushFront(&lruEntry{id: id, data: data})
	l.items[id] = el

	if l.order.Len() > l.capacity {
		last := l.order.Back()
		if last != nil {
			l.order.Remove(last)
			delete(l.items, last.Value.(*lruEntry).id)
		}
	}
}
