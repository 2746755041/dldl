package router

func RegisterGeneratedRoutes(reg *Registry) {
	reg.Register(Route{
		Mid:           104,
		Module:        ModuleUser,
		TargetService: ServicePlayer,
		Handler:       HandleProtocolUpdate,
	})
	reg.Register(Route{
		Mid:           101,
		Module:        ModuleUser,
		TargetService: ServicePlayer,
		Handler:       HandleAccountLogin,
	})
	reg.Register(Route{
		Mid:           114,
		Module:        ModuleUser,
		TargetService: ServicePlayer,
		Handler:       HandleAccountLogin,
	})
	reg.Register(Route{
		Mid:           207,
		Module:        ModuleMap,
		TargetService: ServiceScene,
		NeedLogin:     true,
		RateLimitKey:  "map_move",
		Handler:       HandleMapMessage,
	})
	reg.Register(Route{
		Mid:           216,
		Module:        ModuleMap,
		TargetService: ServiceScene,
		NeedLogin:     true,
		RateLimitKey:  "map_move",
		Handler:       HandleMapMessage,
	})
	reg.Register(Route{
		Mid:           220,
		Module:        ModuleMap,
		TargetService: ServiceScene,
		NeedLogin:     true,
		RateLimitKey:  "map_move",
		Handler:       HandleMapMessage,
	})
	reg.Register(Route{
		Mid:           836,
		Module:        ModuleBattle,
		TargetService: ServiceBattle,
		NeedLogin:     true,
		RateLimitKey:  "battle_op",
		Handler:       HandleBattleMessage,
	})
	reg.Register(Route{
		Mid:           863,
		Module:        ModuleBattle,
		TargetService: ServiceBattle,
		NeedLogin:     true,
		RateLimitKey:  "battle_op",
		Handler:       HandleBattleMessage,
	})
	reg.Register(Route{
		Mid:           874,
		Module:        ModuleBattle,
		TargetService: ServiceBattle,
		NeedLogin:     true,
		RateLimitKey:  "battle_op",
		Handler:       HandleBattleMessage,
	})
	reg.Register(Route{
		Mid:           2501,
		Module:        ModuleGChat,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "chat_send",
		Handler:       HandleSocialMessage,
	})
	reg.Register(Route{
		Mid:           2503,
		Module:        ModuleGChat,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "chat_voice",
		Handler:       HandleSocialMessage,
	})
	reg.Register(Route{
		Mid:           2524,
		Module:        ModuleGChat,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "chat_share",
		Handler:       HandleSocialMessage,
	})
	reg.Register(Route{
		Mid:           2707,
		Module:        ModuleMail,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "mail_claim",
		Handler:       HandleSocialMessage,
	})
	reg.Register(Route{
		Mid:           4303,
		Module:        ModuleGuild,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "guild_op",
		Handler:       HandleSocialMessage,
	})
	reg.Register(Route{
		Mid:           4331,
		Module:        ModuleGuild,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "guild_op",
		Handler:       HandleSocialMessage,
	})
	reg.Register(Route{
		Mid:           6201,
		Module:        ModuleTeam,
		TargetService: ServiceSocial,
		NeedLogin:     true,
		RateLimitKey:  "team_op",
		Handler:       HandleSocialMessage,
	})
}
