package router

import (
	"fmt"
	"sync"
)

type Route struct {
	Mid           Mid
	Module        Module
	TargetService Service
	Handler       HandlerFunc
	NeedLogin     bool
	RateLimitKey  string
}

type Registry struct {
	mu     sync.RWMutex
	routes map[Mid]Route
}

func NewRegistry() *Registry {
	return &Registry{
		routes: make(map[Mid]Route),
	}
}

func (r *Registry) Register(route Route) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.routes[route.Mid]; ok {
		panic(fmt.Sprintf("duplicate route mid=%d", route.Mid))
	}
	r.routes[route.Mid] = route
}

func (r *Registry) Get(mid Mid) (Route, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	route, ok := r.routes[mid]
	return route, ok
}
