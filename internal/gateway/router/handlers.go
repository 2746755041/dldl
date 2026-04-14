package router

func HandleProtocolUpdate(ctx *Context) (*DispatchResult, error) {
	if ctx.Services != nil && ctx.Services.Player != nil {
		return ctx.Services.Player.Handle(ctx, ctx.Route)
	}
	return &DispatchResult{TargetService: ServicePlayer}, nil
}

func HandleAccountLogin(ctx *Context) (*DispatchResult, error) {
	if ctx.Services != nil && ctx.Services.Player != nil {
		return ctx.Services.Player.Handle(ctx, ctx.Route)
	}
	return &DispatchResult{TargetService: ServicePlayer}, nil
}

func HandleMapMessage(ctx *Context) (*DispatchResult, error) {
	if ctx.Services != nil && ctx.Services.Scene != nil {
		return ctx.Services.Scene.Handle(ctx, ctx.Route)
	}
	return &DispatchResult{
		TargetService: ServiceScene,
	}, nil
}

func HandleBattleMessage(ctx *Context) (*DispatchResult, error) {
	if ctx.Services != nil && ctx.Services.Battle != nil {
		return ctx.Services.Battle.Handle(ctx, ctx.Route)
	}
	return &DispatchResult{
		TargetService: ServiceBattle,
	}, nil
}

func HandleSocialMessage(ctx *Context) (*DispatchResult, error) {
	if ctx.Services != nil && ctx.Services.Social != nil {
		return ctx.Services.Social.Handle(ctx, ctx.Route)
	}
	return &DispatchResult{TargetService: ServiceSocial}, nil
}
