package md3e

import (
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"
)

// windowBuildScopes tracks synchronous build scopes for independent windows.
// Each window is nested in order, but windows may enter and leave in any order.
type windowBuildScopes[T any] struct {
	mu      sync.Mutex
	entries []windowBuildScope[T]
}

type windowBuildScope[T any] struct {
	services ui.Services
	value    T
}

func (s *windowBuildScopes[T]) push(services ui.Services, value T) {
	s.mu.Lock()
	s.entries = append(s.entries, windowBuildScope[T]{services: services, value: value})
	s.mu.Unlock()
}

func (s *windowBuildScopes[T]) pop(services ui.Services) {
	s.mu.Lock()
	if i := s.indexLocked(services); i >= 0 {
		s.entries = slices.Delete(s.entries, i, i+1)
	}
	s.mu.Unlock()
}

func (s *windowBuildScopes[T]) current(services ui.Services) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.indexLocked(services); i >= 0 {
		return s.entries[i].value, true
	}
	var zero T
	return zero, false
}

func (s *windowBuildScopes[T]) indexLocked(services ui.Services) int {
	for i := len(s.entries) - 1; i >= 0; i-- {
		if s.entries[i].services == services {
			return i
		}
	}
	return -1
}
