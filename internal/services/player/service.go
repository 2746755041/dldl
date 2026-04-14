package player

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"dldlserver/internal/gateway/codec"
	"dldlserver/internal/gateway/router"
	"dldlserver/internal/state"
	"dldlserver/internal/wire"
)

var bootstrapMIDs = []int32{105, 602, 642, 203, 225, 2702, 2518, 2538}

type Service struct {
	state *state.State
}

func New(shared *state.State) *Service {
	return &Service{state: shared}
}

func (s *Service) Handle(ctx *router.Context, route router.Route) (*router.DispatchResult, error) {
	reader := codec.NewReader(ctx.Packet.Body)

	switch ctx.Packet.Mid {
	case 104:
		version, err := reader.ReadString()
		if err != nil {
			return nil, fmt.Errorf("read protocol version: %w", err)
		}
		ctx.Session.ProtocolVersion = version
		protocolVersion, protocolJSON := s.state.ProtocolInfo()
		slog.Info("recv protocol update", "account", ctx.Session.Account, "client_protocol_version", version)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ProtocolUpdate(protocolVersion, protocolJSON),
			},
		}, nil
	case 101:
		serverID, account, err := readAccountLogin(reader)
		if err != nil {
			return nil, err
		}
		player, _ := s.state.Login(serverID, account)
		bindSession(ctx.Session, player, account)
		slog.Info("recv account login", "account", account, "server_id", serverID, "player_id", player.PlayerID)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets:       loginBootstrapPackets(player, s.state.ChatHistory()),
		}, nil
	case 114:
		serverID, account, err := readPlatformLogin(reader)
		if err != nil {
			return nil, err
		}
		player, _ := s.state.Login(serverID, account)
		bindSession(ctx.Session, player, account)
		slog.Info("recv platform login", "account", account, "server_id", serverID, "player_id", player.PlayerID)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets:       loginBootstrapPackets(player, s.state.ChatHistory()),
		}, nil
	case 102:
		playerID, token, _, err := readAccountReLogin(reader)
		if err != nil {
			return nil, err
		}
		account := reloginAccount(token)
		serverID := int32(1)
		if existing := s.state.ByAccount(account); existing != nil {
			serverID = existing.ServerID
		}
		player, _ := s.state.Login(serverID, account)
		bindSession(ctx.Session, player, account)
		slog.Info("recv account relogin", "account", account, "player_id", playerID)
		packets := []router.Packet{wire.AccountReLogin(player.LastReloginToken)}
		packets = append(packets, postLoginInitPackets(player, s.state.ChatHistory())...)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets:       packets,
		}, nil
	case 603:
		clientTime, err := reader.ReadLong()
		if err != nil {
			return nil, fmt.Errorf("read heart time: %w", err)
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.PlayerHeart(clientTime),
			},
		}, nil
	case 637:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets:       postLoginInitPackets(player, s.state.ChatHistory()),
		}, nil
	case 638:
		name, err := reader.ReadString()
		if err != nil {
			return nil, fmt.Errorf("read create role name: %w", err)
		}
		player := s.state.SetPlayerName(ctx.Session.Account, name)
		if player == nil {
			return emptyResult(route), nil
		}
		bindSession(ctx.Session, player, ctx.Session.Account)
		slog.Info("recv create role", "account", ctx.Session.Account, "player_id", player.PlayerID, "name", player.Name)
		packets := []router.Packet{wire.CreateRole(player)}
		packets = append(packets, loginBootstrapPackets(player, s.state.ChatHistory())...)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets:       packets,
		}, nil
	case 643:
		player := s.state.QueryClientData(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ClientData(player),
			},
		}, nil
	case 85:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.NotificationPanel(player.Notification),
			},
		}, nil
	case 666:
		if _, err := reader.ReadInt(); err != nil {
			return nil, fmt.Errorf("read resources reward type: %w", err)
		}
		if _, err := reader.ReadInt(); err != nil {
			return nil, fmt.Errorf("read resources reward id: %w", err)
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ResourcesReward(nil),
			},
		}, nil
	case 677:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.PlayerCommonInfo(),
			},
		}, nil
	case 695:
		if _, err := reader.ReadInt(); err != nil {
			return nil, fmt.Errorf("read pic quality: %w", err)
		}
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.PlayerBattleBrief(player),
			},
		}, nil
	case 1110:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.NpcAnswerInfo(),
			},
		}, nil
	case 1112:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.PlayerNpcInfo(),
			},
		}, nil
	case 1313:
		return emptyResult(route), nil
	case 1401:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.FunctionInfos(player.FunctionOpenIDs, player.FunctionOpenTime),
			},
		}, nil
	case 1629:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ItemUseNums(),
			},
		}, nil
	case 901:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.TaskPanel(),
			},
		}, nil
	case 1601:
		if _, err := reader.ReadInt(); err != nil {
			return nil, fmt.Errorf("read bag type: %w", err)
		}
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.BagMessage(player.Items),
			},
		}, nil
	case 1636:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ItemRemoveNums(),
			},
		}, nil
	case 1637:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.PandoraConfigs(),
			},
		}, nil
	case 1642:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ItemTypePeriodPanel(),
			},
		}, nil
	case 1644:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ItemGiftPanel(),
			},
		}, nil
	case 2101:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.CardBag(player),
			},
		}, nil
	case 2166:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.SoulLinkPanel(player.SoulLinks),
			},
		}, nil
	case 2185:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.LineupList(player),
			},
		}, nil
	case 2201:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.GameSetInfo(player.GameSet),
			},
		}, nil
	case 2301:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.CurrencyInfo(player),
			},
		}, nil
	case 24902:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.XianNiInfo(player.Xianni),
			},
		}, nil
	case 30205:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.NoticeRecord(),
			},
		}, nil
	case 3218:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.QWelfarePanel(),
			},
		}, nil
	case 3801:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ActivityAllSnapshot(time.Now().UnixMilli()),
			},
		}, nil
	case 5004:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.TimeLimitedActivityPanel(),
			},
		}, nil
	case 7854:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.CardBattleRoomPanel(),
			},
		}, nil
	case 7865:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.CardBattlePanel(),
			},
		}, nil
	case 8501:
		player := s.state.ByAccount(ctx.Session.Account)
		if player == nil {
			return emptyResult(route), nil
		}
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.LevelSealInfo(player.LevelSeal),
			},
		}, nil
	default:
		return emptyResult(route), nil
	}
}

func loginBootstrapPackets(player *state.Player, history []state.ChatMessage) []router.Packet {
	slog.Info("send login bootstrap", "account", player.Account, "player_id", player.PlayerID, "mids", bootstrapMIDs)
	packets := []router.Packet{wire.AccountLogin(player, false)}
	return append(packets, postLoginInitPackets(player, history)...)
}

func postLoginInitPackets(player *state.Player, history []state.ChatMessage) []router.Packet {
	return []router.Packet{
		wire.MyPlayerInfo(player),
		wire.ClientData(player),
		wire.MapEnter(player),
		wire.MapVisibleObjectsEmpty(),
		wire.MailInfo(player.Mails),
		wire.ChatInfo(player),
		wire.ChatHistory(history, player),
	}
}

func readAccountLogin(reader *codec.Reader) (int32, string, error) {
	serverID, err := reader.ReadInt()
	if err != nil {
		return 0, "", fmt.Errorf("read serverId: %w", err)
	}
	account, err := reader.ReadString()
	if err != nil {
		return 0, "", fmt.Errorf("read account: %w", err)
	}
	if _, err := reader.ReadString(); err != nil {
		return 0, "", fmt.Errorf("read languageCode: %w", err)
	}
	if _, err := reader.ReadBool(); err != nil {
		return 0, "", fmt.Errorf("read skipInitStory: %w", err)
	}
	if _, err := reader.ReadBool(); err != nil {
		return 0, "", fmt.Errorf("read mainCity: %w", err)
	}
	return serverID, account, nil
}

func readPlatformLogin(reader *codec.Reader) (int32, string, error) {
	if _, err := reader.ReadString(); err != nil {
		return 0, "", fmt.Errorf("read platform: %w", err)
	}
	serverID, err := reader.ReadInt()
	if err != nil {
		return 0, "", fmt.Errorf("read serverId: %w", err)
	}
	account, err := reader.ReadString()
	if err != nil {
		return 0, "", fmt.Errorf("read account: %w", err)
	}
	for _, label := range []string{
		"mobile", "os", "imei", "pid", "gid", "ext", "sign", "version", "osVersion",
	} {
		if _, err := reader.ReadString(); err != nil {
			return 0, "", fmt.Errorf("read %s: %w", label, err)
		}
	}
	if _, err := reader.ReadInt(); err != nil {
		return 0, "", fmt.Errorf("read netType: %w", err)
	}
	if _, err := reader.ReadString(); err != nil {
		return 0, "", fmt.Errorf("read phoneBrand: %w", err)
	}
	if _, err := reader.ReadInt(); err != nil {
		return 0, "", fmt.Errorf("read emulator: %w", err)
	}
	if _, err := reader.ReadString(); err != nil {
		return 0, "", fmt.Errorf("read adid: %w", err)
	}
	if _, err := reader.ReadBool(); err != nil {
		return 0, "", fmt.Errorf("read skipInitStory: %w", err)
	}
	if _, err := reader.ReadString(); err != nil {
		return 0, "", fmt.Errorf("read languageCode: %w", err)
	}
	if _, err := reader.ReadBool(); err != nil {
		return 0, "", fmt.Errorf("read mainCity: %w", err)
	}
	return serverID, account, nil
}

func readAccountReLogin(reader *codec.Reader) (int64, string, bool, error) {
	playerID, err := reader.ReadLong()
	if err != nil {
		return 0, "", false, fmt.Errorf("read userId: %w", err)
	}
	token, err := reader.ReadString()
	if err != nil {
		return 0, "", false, fmt.Errorf("read token: %w", err)
	}
	enterBattle, err := reader.ReadBool()
	if err != nil {
		return 0, "", false, fmt.Errorf("read enterBattle: %w", err)
	}
	return playerID, token, enterBattle, nil
}

func reloginAccount(token string) string {
	if strings.HasSuffix(token, "-local-token") {
		account := strings.TrimSuffix(token, "-local-token")
		if account != "" {
			return account
		}
	}
	return "local_tester"
}

func bindSession(session *router.Session, player *state.Player, account string) {
	session.Account = account
	session.RoleID = uint64(player.PlayerID)
	session.ZoneID = player.ServerID
}

func emptyResult(route router.Route) *router.DispatchResult {
	return &router.DispatchResult{TargetService: route.TargetService}
}
