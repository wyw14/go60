package manifest

import (
	"sync"
	"example.com/go60/part"
)

type Store struct {
	mu sync.RWMutex
	items map[string]part.UploadPart
}

func New() *Store { return &Store{items: make(map[string]part.UploadPart)} }

func (s *Store) Save(e part.UploadPart) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (part.UploadPart, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
