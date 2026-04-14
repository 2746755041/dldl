package social

import (
	"fmt"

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
	case 2501:
		msg, err := readChatRequest(reader)
		if err != nil {
			return nil, err
		}
		player, msg = s.state.AddChat(ctx.Session.Account, msg)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.Chat(player, msg),
			},
		}, nil
	case 2517:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ChatInfo(player),
			},
		}, nil
	case 2541:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.ChatHistory(s.state.ChatHistory(), player),
			},
		}, nil
	case 2701:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MailInfo(s.state.Mails(ctx.Session.Account)),
			},
		}, nil
	case 6227:
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.TeamInfo(),
			},
		}, nil
	case 2705:
		mailID, err := reader.ReadLong()
		if err != nil {
			return nil, fmt.Errorf("read mail id: %w", err)
		}
		s.state.ReadMail(ctx.Session.Account, mailID)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MailRead(mailID),
			},
		}, nil
	case 2707:
		mailIDs, err := reader.ReadTypedLongList()
		if err != nil {
			return nil, fmt.Errorf("read reward mail ids: %w", err)
		}
		s.state.RewardMails(ctx.Session.Account, mailIDs)
		updatedMails := s.state.Mails(ctx.Session.Account)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MailReward(mailIDs),
				wire.MailInfo(updatedMails),
			},
		}, nil
	case 2709:
		mailIDs, err := reader.ReadTypedLongList()
		if err != nil {
			return nil, fmt.Errorf("read remove mail ids: %w", err)
		}
		s.state.RemoveMails(ctx.Session.Account, mailIDs)
		updatedMails := s.state.Mails(ctx.Session.Account)
		return &router.DispatchResult{
			TargetService: route.TargetService,
			Packets: []router.Packet{
				wire.MailRemove(mailIDs),
				wire.MailInfo(updatedMails),
			},
		}, nil
	default:
		return &router.DispatchResult{TargetService: route.TargetService}, nil
	}
}

func readChatRequest(reader *codec.Reader) (state.ChatMessage, error) {
	chatType, err := reader.ReadInt()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read chatType: %w", err)
	}
	targetID, err := reader.ReadLong()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read targetId: %w", err)
	}
	noticeID, err := reader.ReadInt()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read noticeId: %w", err)
	}
	clientLink, err := reader.ReadString()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read clientLink: %w", err)
	}
	strings, err := reader.ReadTypedStringList()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read string params: %w", err)
	}
	hides, err := reader.ReadTypedStringList()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read hide params: %w", err)
	}
	ints, err := reader.ReadTypedIntList()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read int params: %w", err)
	}
	if err := skipChatItemList(reader); err != nil {
		return state.ChatMessage{}, err
	}
	param, err := reader.ReadString()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read param: %w", err)
	}
	if _, err := reader.ReadTypedLongList(); err != nil {
		return state.ChatMessage{}, fmt.Errorf("read playerList: %w", err)
	}
	if err := skipItemMuseumList(reader); err != nil {
		return state.ChatMessage{}, err
	}
	faceEmoji, err := reader.ReadInt()
	if err != nil {
		return state.ChatMessage{}, fmt.Errorf("read faceEmoji: %w", err)
	}

	// Some client branches stop after faceEmoji, while others append an ItemKeyValueBean.
	if reader.Remaining() > 0 {
		if _, err := reader.ReadInt(); err != nil {
			return state.ChatMessage{}, fmt.Errorf("read lineup prototype: %w", err)
		}
	}
	if reader.Remaining() > 0 {
		if _, err := reader.ReadInt(); err != nil {
			return state.ChatMessage{}, fmt.Errorf("read lineup num: %w", err)
		}
	}
	return state.ChatMessage{
		ChatType:   chatType,
		TargetID:   targetID,
		NoticeID:   noticeID,
		ClientLink: clientLink,
		Strings:    strings,
		Hides:      hides,
		Ints:       ints,
		Param:      param,
		FaceEmoji:  faceEmoji,
	}, nil
}

func skipChatItemList(reader *codec.Reader) error {
	header, err := reader.ReadShort()
	if err != nil {
		return fmt.Errorf("read chat items header: %w", err)
	}
	if header == -1 {
		return nil
	}
	if header != -24 {
		return fmt.Errorf("unsupported chat items header: %d", header)
	}

	size, err := reader.ReadInt()
	if err != nil {
		return fmt.Errorf("read chat items size: %w", err)
	}
	if _, err := reader.ReadByte(); err != nil {
		return fmt.Errorf("read chat items mode: %w", err)
	}
	beanID, err := reader.ReadShort()
	if err != nil {
		return fmt.Errorf("read chat items bean id: %w", err)
	}
	if beanID != 2509 {
		return fmt.Errorf("unexpected chat items bean id: %d", beanID)
	}

	for i := 0; i < int(size); i++ {
		if _, err := reader.ReadInt(); err != nil {
			return fmt.Errorf("read chat item type: %w", err)
		}
		if _, err := reader.ReadLong(); err != nil {
			return fmt.Errorf("read chat item id: %w", err)
		}
	}
	return nil
}

func skipItemMuseumList(reader *codec.Reader) error {
	header, err := reader.ReadShort()
	if err != nil {
		return fmt.Errorf("read share item list header: %w", err)
	}
	if header == -1 {
		return nil
	}
	if header != -24 {
		return fmt.Errorf("unsupported share item list header: %d", header)
	}

	size, err := reader.ReadInt()
	if err != nil {
		return fmt.Errorf("read share item list size: %w", err)
	}
	if _, err := reader.ReadByte(); err != nil {
		return fmt.Errorf("read share item list mode: %w", err)
	}
	beanID, err := reader.ReadShort()
	if err != nil {
		return fmt.Errorf("read share item list bean id: %w", err)
	}
	if beanID != 1611 {
		return fmt.Errorf("unexpected share item bean id: %d", beanID)
	}

	for i := 0; i < int(size); i++ {
		if err := skipItemMuseum(reader); err != nil {
			return err
		}
	}
	return nil
}

func skipItemMuseum(reader *codec.Reader) error {
	for listIndex := 0; listIndex < 21; listIndex++ {
		header, err := reader.ReadShort()
		if err != nil {
			return fmt.Errorf("read museum sub list header: %w", err)
		}
		if header == -1 {
			continue
		}
		if header != -24 {
			return fmt.Errorf("unexpected museum sub list header %d at index %d", header, listIndex)
		}
		size, err := reader.ReadInt()
		if err != nil {
			return fmt.Errorf("read museum sub list size: %w", err)
		}
		if _, err := reader.ReadByte(); err != nil {
			return fmt.Errorf("read museum sub list mode: %w", err)
		}
		if _, err := reader.ReadShort(); err != nil {
			return fmt.Errorf("read museum sub list bean id: %w", err)
		}
		for i := 0; i < int(size); i++ {
			if listIndex == 0 {
				if err := skipItemIcon(reader); err != nil {
					return err
				}
				continue
			}
			if listIndex == 1 {
				if err := skipItem(reader); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("unsupported non-empty museum list index %d", listIndex)
		}
	}
	return nil
}

func skipItemIcon(reader *codec.Reader) error {
	if _, err := reader.ReadLong(); err != nil {
		return err
	}
	for i := 0; i < 3; i++ {
		if _, err := reader.ReadInt(); err != nil {
			return err
		}
	}
	if _, err := reader.ReadBool(); err != nil {
		return err
	}
	for i := 0; i < 3; i++ {
		if _, err := reader.ReadInt(); err != nil {
			return err
		}
	}
	return nil
}

func skipItem(reader *codec.Reader) error {
	if _, err := reader.ReadLong(); err != nil {
		return err
	}
	for i := 0; i < 2; i++ {
		if _, err := reader.ReadInt(); err != nil {
			return err
		}
	}
	if _, err := reader.ReadBool(); err != nil {
		return err
	}
	if _, err := reader.ReadLong(); err != nil {
		return err
	}
	if _, err := reader.ReadLong(); err != nil {
		return err
	}
	if _, err := reader.ReadBool(); err != nil {
		return err
	}
	if _, err := reader.ReadInt(); err != nil {
		return err
	}
	if _, err := reader.ReadIntList(); err != nil {
		return err
	}
	if _, err := reader.ReadInt(); err != nil {
		return err
	}
	if _, err := reader.ReadString(); err != nil {
		return err
	}
	return nil
}
