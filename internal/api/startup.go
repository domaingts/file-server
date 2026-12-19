package api

import (
	"net/http"
	"sync/atomic"
)

type startupTarget struct {
	handler http.Handler
}

type Startup struct {
	target atomic.Pointer[startupTarget]
}

func NewStartup() *Startup {
	startup := &Startup{}
	startup.target.Store(&startupTarget{})
	return startup
}

func (s *Startup) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s == nil {
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}

	target := s.target.Load()
	if target == nil {
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}
	target.handler.ServeHTTP(w, r)
}

func (s *Startup) ActivateReady(fullHandler http.Handler) {
	if fullHandler == nil {
		panic("startup: nil handler")
	}
	s.target.Store(&startupTarget{handler: fullHandler})
}
