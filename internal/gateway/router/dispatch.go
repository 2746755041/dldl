package router

import "fmt"

func Dispatch(reg *Registry, ctx *Context) (*DispatchResult, error) {
	route, ok := reg.Get(ctx.Packet.Mid)
	if !ok {
		return nil, fmt.Errorf("mid %d is not registered", ctx.Packet.Mid)
	}

	if route.NeedLogin && (ctx.Session == nil || ctx.Session.RoleID == 0) {
		return nil, fmt.Errorf("mid %d requires login", ctx.Packet.Mid)
	}

	ctx.Route = route

	if route.Handler != nil {
		return route.Handler(ctx)
	}

	if ctx.Services != nil {
		switch route.TargetService {
		case ServicePlayer:
			if ctx.Services.Player != nil {
				return ctx.Services.Player.Handle(ctx, route)
			}
		case ServiceScene:
			if ctx.Services.Scene != nil {
				return ctx.Services.Scene.Handle(ctx, route)
			}
		case ServiceBattle:
			if ctx.Services.Battle != nil {
				return ctx.Services.Battle.Handle(ctx, route)
			}
		case ServiceSocial:
			if ctx.Services.Social != nil {
				return ctx.Services.Social.Handle(ctx, route)
			}
		}
	}

	return &DispatchResult{
		TargetService: route.TargetService,
	}, nil
}
