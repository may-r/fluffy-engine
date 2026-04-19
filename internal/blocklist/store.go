package blocklist

import (
	"strings"
	"sync"
	"sync/atomic"
)

// Store is a concurrent read-optimised set of blocked domain names.
type Store struct {
	mu      sync.RWMutex
	domains map[string]struct{}
}

func NewStore() *Store {
	return &Store{
		domains: make(map[string]struct{}),
	}
}

func (s *Store) Add(domain string) {
	d := normalise(domain)
	if d == "" {
		return
	}
	s.mu.Lock()
	s.domains[d] = struct{}{}
	s.mu.Unlock()
}

func (s *Store) AddBatch(domains []string) {
	s.mu.Lock()
	for _, d := range domains {
		n := normalise(d)
		if n != "" {
			s.domains[n] = struct{}{}
		}
	}
	s.mu.Unlock()
}

// IsBlocked checks if the given qname (as returned by miekg/dns, with trailing dot) is blocked.
// It checks exact match and wildcard parent entries (*.sub.example.com).
func (s *Store) IsBlocked(qname string) bool {
	d := normalise(qname)
	if d == "" {
		return false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.domains[d]; ok {
		return true
	}

	// check wildcard entries for each label prefix
	parts := strings.Split(d, ".")
	for i := 1; i < len(parts)-1; i++ {
		parent := strings.Join(parts[i:], ".")
		wildcard := "*." + parent
		if _, ok := s.domains[wildcard]; ok {
			return true
		}
	}

	return false
}

func (s *Store) Len() int {
	s.mu.RLock()
	n := len(s.domains)
	s.mu.RUnlock()
	return n
}

func (s *Store) Reset() {
	s.mu.Lock()
	s.domains = make(map[string]struct{})
	s.mu.Unlock()
}

// AtomicStorePtr wraps an atomic pointer to a Store for zero-downtime refreshes.
type AtomicStorePtr struct {
	ptr atomic.Pointer[Store]
}

func NewAtomicStorePtr(s *Store) *AtomicStorePtr {
	a := &AtomicStorePtr{}
	a.ptr.Store(s)
	return a
}

func (a *AtomicStorePtr) Load() *Store {
	return a.ptr.Load()
}

func (a *AtomicStorePtr) Swap(s *Store) {
	a.ptr.Store(s)
}

func normalise(domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	d = strings.TrimSuffix(d, ".")
	return d
}
