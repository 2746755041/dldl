package scene

import (
	"fmt"
	"log/slog"

	"dldlserver/internal/gateway/codec"
	"dldlserver/internal/gateway/router"
	"dldlserver/internal/state"
	"dldlserver/internal/wire"
)

type Service struct {
	state *state.State
}

func New(shared *state.State) *Service {
	return &Service{state: shared}
}

func (s *Service) Handle(ctx *router.Context, route router.Route) (*router.DispatchResult, error) {
	reader := codec.NewReader(ctx.Packet.Body)
	player := s.state.ByAccount(ctx.Session.Account)
	if player == nil {
		return &router.DispatchResult{TargetService: route.TargetService}, nil
	}

	switch ctx.Packet.Mid {
	case 201:
		hitBlock, err := reader.ReadBool()
		if err != nil {
			return nil, fmt.Errorf("read hitBlock: %w", err)
		}
		current, err := readPoint(reader)
		if err != nil {
			return nil, err
		}
		if _, err := reader.ReadLong(); err != nil {
			return nil, fmt.Errorf("read playerId: %w", err)
		}
		player = s.state.Jump(ctx.Session.Account, current)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MapJump(player.PlayerID, hitBlock),
			},
		}, nil
	case 204:
		playerID, err := reader.ReadLong()
		if err != nil {
			return nil, fmt.Errorf("read playerId: %w", err)
		}
		mapID, err := reader.ReadInt()
		if err != nil {
			return nil, fmt.Errorf("read mapId: %w", err)
		}
		player = s.state.MarkMapLoaded(ctx.Session.Account, mapID)
		if player != nil {
			slog.Info("recv map load finish", "account", ctx.Session.Account, "player_id", playerID, "map_id", mapID)
		}
		return &router.DispatchResult{TargetService: route.TargetService}, nil
	case 205:
		mapID, err := reader.ReadInt()
		if err != nil {
			return nil, fmt.Errorf("read mapId: %w", err)
		}
		lineID, err := reader.ReadInt()
		if err != nil {
			return nil, fmt.Errorf("read lineId: %w", err)
		}
		player = s.state.ChangeMap(ctx.Session.Account, mapID, lineID)
		if player == nil {
			return &router.DispatchResult{TargetService: route.TargetService}, nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MapEnter(player),
				wire.MapVisibleObjectsEmpty(),
			},
		}, nil
	case 207:
		current, destination, err := readMovePacket(reader)
		if err != nil {
			return nil, err
		}
		player = s.state.Move(ctx.Session.Account, current, destination)
		s.logFirstMove(ctx.Session.Account, player)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MapRun(player.PlayerID, current, destination),
			},
		}, nil
	case 216:
		current, direction, err := readMovePacket(reader)
		if err != nil {
			return nil, err
		}
		player = s.state.Stop(ctx.Session.Account, current, direction)
		s.logFirstMove(ctx.Session.Account, player)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MapStop(player.PlayerID, current),
			},
		}, nil
	case 220:
		current, destination, err := readMovePacket(reader)
		if err != nil {
			return nil, err
		}
		player = s.state.Move(ctx.Session.Account, current, destination)
		s.logFirstMove(ctx.Session.Account, player)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MapFly(player.PlayerID, current, destination),
			},
		}, nil
	default:
		return &router.DispatchResult{TargetService: route.TargetService}, nil
	}
}

func (s *Service) logFirstMove(account string, player *state.Player) {
	if player == nil {
		return
	}
	if s.state.MarkFirstMove(account) {
		slog.Info("recv first map move", "account", account, "player_id", player.PlayerID, "map_id", player.SceneMapID)
	}
}

func readMovePacket(reader *codec.Reader) (state.Position, state.Position, error) {
	current, err := readPoint(reader)
	if err != nil {
		return state.Position{}, state.Position{}, err
	}
	destination, err := readPoint(reader)
	if err != nil {
		return state.Position{}, state.Position{}, err
	}
	if _, err := reader.ReadLong(); err != nil {
		return state.Position{}, state.Position{}, fmt.Errorf("read playerId: %w", err)
	}
	return current, destination, nil
}

func readPoint(reader *codec.Reader) (state.Position, error) {
	x, err := reader.ReadInt()
	if err != nil {
		return state.Position{}, fmt.Errorf("read point x: %w", err)
	}
	y, err := reader.ReadInt()
	if err != nil {
		return state.Position{}, fmt.Errorf("read point y: %w", err)
	}
	z, err := reader.ReadInt()
	if err != nil {
		return state.Position{}, fmt.Errorf("read point z: %w", err)
	}
	return state.Position{X: x, Y: y, Z: z}, nil
}
