package dispatch

import (
	"context"

	"dldlserver/internal/gateway/router"
)

type Dispatcher struct {
	registry *router.Registry
	services *router.Services
}

func New(registry *router.Registry, services *router.Services) *Dispatcher {
	return &Dispatcher{
		registry: registry,
		services: services,
	}
}

func (d *Dispatcher) Dispatch(ctx context.Context, session *router.Session, packet router.Packet) (*router.DispatchResult, error) {
	return router.Dispatch(d.registry, &router.Context{
		Context: ctx,
		Session: session,
		Packet:  packet,
		Services: d.services,
	})
}
