package battle

import (
	"dldlserver/internal/gateway/router"
	"dldlserver/internal/wire"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Handle(ctx *router.Context, route router.Route) (*router.DispatchResult, error) {
	switch ctx.Packet.Mid {
	case 864:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.BattleFinishIDs(nil),
			},
		}, nil
	case 875:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.BattleRewardList(nil),
			},
		}, nil
	default:
		return &router.DispatchResult{TargetService: route.TargetService}, nil
	}
}
