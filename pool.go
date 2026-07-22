package main

import (
	"log"
	"sync/atomic"
)

// ServerPool holds a collection of backends
type ServerPool struct {
	backends []*Backend
	current  uint64
}

// AddBackend to the server pool
func (s *ServerPool) AddBackend(backend *Backend) {
	s.backends = append(s.backends, backend)
}

// NextIndex atomically increases the counter and returns an index
func (s *ServerPool) NextIndex() int {
	return int(atomic.AddUint64(&s.current, uint64(1)) % uint64(len(s.backends)))
}

// GetNextPeer returns the next active backend to route the request to
func (s *ServerPool) GetNextPeer() *Backend {
	// Loop through the backends to find an active one
	next := s.NextIndex()
	l := len(s.backends) + next // start from next and move a full cycle
	for i := next; i < l; i++ {
		idx := i % len(s.backends)
		if s.backends[idx].IsAlive() {
			if i != next {
				// Mark the current atomically to the selected active backend
				atomic.StoreUint64(&s.current, uint64(idx))
			}
			return s.backends[idx]
		}
	}
	return nil
}

// MarkBackendStatus changes the status of a backend
func (s *ServerPool) MarkBackendStatus(backendUrl string, alive bool) {
	for _, b := range s.backends {
		if b.URL.String() == backendUrl {
			b.SetAlive(alive)
			status := "DOWN"
			if alive {
				status = "UP"
			}
			log.Printf("%s is [%s]\n", backendUrl, status)
			break
		}
	}
}

// HealthCheck pings the backends and updates the status
func (s *ServerPool) HealthCheck() {
	for _, b := range s.backends {
		alive := isBackendAlive(b.URL)
		b.SetAlive(alive)
		status := "DOWN"
		if alive {
			status = "UP"
		}
		log.Printf("%s [%s]\n", b.URL, status)
	}
}
