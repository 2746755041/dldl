package router

func RegisterLocalstackRoutes(reg *Registry) {
	routes := []Route{
		{Mid: 85, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 901, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1110, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1112, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1313, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1401, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1601, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1629, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1636, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1637, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1642, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 1644, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 2101, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 2166, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 2185, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 2201, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 2301, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 24902, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 30205, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 3218, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 3801, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 5004, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 7854, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 7865, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
		{Mid: 8501, Module: ModulePlayer, TargetService: ServicePlayer, NeedLogin: true},
	}

	for _, route := range routes {
		if _, ok := reg.Get(route.Mid); ok {
			continue
		}
		reg.Register(route)
	}
}
