package server

import (
	"container/list"
	"sync"
	"time"

	"github.com/miekg/dns"
)

type cacheKey struct {
	name  string
	qtype uint16
}

type cacheEntry struct {
	msg     *dns.Msg
	cached  time.Time
	minTTL  uint32
}

type Cache struct {
	mu       sync.Mutex
	items    map[cacheKey]*list.Element
	lru      *list.List
	maxSize  int
	maxTTL   time.Duration
}

func NewCache(size int, maxTTL time.Duration) *Cache {
	return &Cache{
		items:   make(map[cacheKey]*list.Element, size),
		lru:     list.New(),
		maxSize: size,
		maxTTL:  maxTTL,
	}
}

func (c *Cache) Get(name string, qtype uint16) *dns.Msg {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey{name: name, qtype: qtype}
	el, ok := c.items[key]
	if !ok {
		return nil
	}

	entry := el.Value.(*cacheEntry)
	elapsed := uint32(time.Since(entry.cached).Seconds())
	if elapsed >= entry.minTTL {
		c.lru.Remove(el)
		delete(c.items, key)
		return nil
	}

	c.lru.MoveToFront(el)

	// return a copy with adjusted TTLs
	msg := entry.msg.Copy()
	adjustTTLs(msg, elapsed)
	return msg
}

func (c *Cache) Set(name string, qtype uint16, msg *dns.Msg) {
	minTTL := minMsgTTL(msg, c.maxTTL)
	if minTTL == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey{name: name, qtype: qtype}

	if el, ok := c.items[key]; ok {
		c.lru.MoveToFront(el)
		el.Value = &cacheEntry{msg: msg.Copy(), cached: time.Now(), minTTL: minTTL}
		return
	}

	if c.lru.Len() >= c.maxSize {
		oldest := c.lru.Back()
		if oldest != nil {
			entry := oldest.Value.(*cacheEntry)
			delete(c.items, cacheKey{name: entry.msg.Question[0].Name, qtype: entry.msg.Question[0].Qtype})
			c.lru.Remove(oldest)
		}
	}

	entry := &cacheEntry{msg: msg.Copy(), cached: time.Now(), minTTL: minTTL}
	el := c.lru.PushFront(entry)
	c.items[key] = el
}

func adjustTTLs(msg *dns.Msg, elapsed uint32) {
	for _, rr := range msg.Answer {
		hdr := rr.Header()
		if hdr.Ttl > elapsed {
			hdr.Ttl -= elapsed
		} else {
			hdr.Ttl = 0
		}
	}
	for _, rr := range msg.Ns {
		hdr := rr.Header()
		if hdr.Ttl > elapsed {
			hdr.Ttl -= elapsed
		} else {
			hdr.Ttl = 0
		}
	}
}

func minMsgTTL(msg *dns.Msg, maxTTL time.Duration) uint32 {
	cap := uint32(maxTTL.Seconds())
	min := cap
	for _, rr := range msg.Answer {
		if t := rr.Header().Ttl; t < min {
			min = t
		}
	}
	if min == cap && len(msg.Answer) == 0 {
		// negative cache: use SOA TTL
		for _, rr := range msg.Ns {
			if soa, ok := rr.(*dns.SOA); ok {
				if soa.Minttl < min {
					min = soa.Minttl
				}
			}
		}
	}
	return min
}
