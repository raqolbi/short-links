package links

import (
	"container/list"
	"sync"
	"time"
)

// Cache remembers where the links go that were opened last. It has room for a fixed number of them,
// and after a while it no longer believes what it knows.
type Cache struct {
	mu    sync.Mutex
	room  int
	keep  time.Duration
	order *list.List // the one that was opened last is in front
	boxes map[string]*list.Element

	hits, misses int64
}

type box struct {
	code, target string
	until        time.Time
}

func NewCache(room int, keep time.Duration) *Cache {
	return &Cache{room: room, keep: keep, order: list.New(), boxes: make(map[string]*list.Element)}
}

func (c *Cache) Get(code string) (target string, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if place, ok := c.boxes[code]; ok {
		b := place.Value.(box)
		if time.Now().Before(b.until) {
			c.order.MoveToFront(place)
			c.hits++
			return b.target, true
		}
		c.takeOut(place)
	}
	c.misses++
	return "", false
}

func (c *Cache) Put(code, target string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if old, ok := c.boxes[code]; ok {
		c.takeOut(old)
	}
	c.boxes[code] = c.order.PushFront(box{code, target, time.Now().Add(c.keep)})
	if c.order.Len() > c.room {
		c.takeOut(c.order.Back())
	}
}

// Drop forgets one link, because it has changed.
func (c *Cache) Drop(code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if place, ok := c.boxes[code]; ok {
		c.takeOut(place)
	}
}

// Counts says how often something was there, and how often it was not.
func (c *Cache) Counts() (hits, misses int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}

func (c *Cache) takeOut(place *list.Element) {
	delete(c.boxes, place.Value.(box).code)
	c.order.Remove(place)
}
