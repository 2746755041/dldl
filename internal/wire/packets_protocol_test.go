package wire

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"dldlserver/internal/gateway/codec"
	"dldlserver/internal/state"
)

type protocolAttr struct {
	Type int32 `json:"type"`
	VT   int32 `json:"vt,omitempty"`
}

type protocolEntry struct {
	Mid  int32          `json:"mid"`
	Attr []protocolAttr `json:"attr"`
}

type protocolSpec struct {
	Cmd []protocolEntry `json:"cmd"`
}

type protocolParser struct {
	defs map[int32][]protocolAttr
}

func TestBootstrapPacketsMatchProtocol(t *testing.T) {
	parser := loadProtocolParser(t)
	gameState := state.New()
	player, _ := gameState.Login(1, "local_tester")
	history := []state.ChatMessage{
		{
			ChatType:   1,
			NoticeID:   0,
			Param:      "local protocol smoke",
			FaceEmoji:  0,
			SentAt:     time.Unix(1, 0).UnixMilli(),
			SenderID:   player.PlayerID,
			SenderName: player.Name,
		},
	}

	cases := []struct {
		name string
		mid  int32
		body []byte
	}{
		{name: "105 AccountLogin", mid: 105, body: AccountLogin(player, false).Body},
		{name: "602 MyPlayerInfo", mid: 602, body: MyPlayerInfo(player).Body},
		{name: "2518 ChatInfo", mid: 2518, body: ChatInfo(player).Body},
		{name: "2538 ChatHistory", mid: 2538, body: ChatHistory(history, player).Body},
		{name: "642 ClientData", mid: 642, body: ClientData(player).Body},
		{name: "203 MapEnter", mid: 203, body: MapEnter(player).Body},
		{name: "225 MapVisibleObjectsEmpty", mid: 225, body: MapVisibleObjectsEmpty().Body},
		{name: "2702 MailInfo", mid: 2702, body: MailInfo(player.Mails).Body},
		{name: "604 PlayerHeart", mid: 604, body: PlayerHeart(1).Body},
		{name: "678 PlayerCommonInfo", mid: 678, body: PlayerCommonInfo().Body},
		{name: "696 PlayerBattleBrief", mid: 696, body: PlayerBattleBrief(player).Body},
		{name: "84 NotificationPanel", mid: 84, body: NotificationPanel(player.Notification).Body},
		{name: "905 TaskPanel", mid: 905, body: TaskPanel().Body},
		{name: "1111 NpcAnswerInfo", mid: 1111, body: NpcAnswerInfo().Body},
		{name: "1113 PlayerNpcInfo", mid: 1113, body: PlayerNpcInfo().Body},
		{name: "1402 FunctionInfos", mid: 1402, body: FunctionInfos(player.FunctionOpenIDs, player.FunctionOpenTime).Body},
		{name: "1630 ItemUseNums", mid: 1630, body: ItemUseNums().Body},
		{name: "1635 ItemRemoveNums", mid: 1635, body: ItemRemoveNums().Body},
		{name: "1643 ItemTypePeriodPanel", mid: 1643, body: ItemTypePeriodPanel().Body},
		{name: "1645 ItemGiftPanel", mid: 1645, body: ItemGiftPanel().Body},
		{name: "1602 BagMessage", mid: 1602, body: BagMessage(player.Items).Body},
		{name: "2102 CardBag", mid: 2102, body: CardBag(player).Body},
		{name: "2167 SoulLinkPanel", mid: 2167, body: SoulLinkPanel(player.SoulLinks).Body},
		{name: "2186 LineupList", mid: 2186, body: LineupList(player).Body},
		{name: "2203 GameSetInfo", mid: 2203, body: GameSetInfo(player.GameSet).Body},
		{name: "2302 CurrencyInfo", mid: 2302, body: CurrencyInfo(player).Body},
		{name: "24903 XianNiInfo", mid: 24903, body: XianNiInfo(player.Xianni).Body},
		{name: "30206 NoticeRecord", mid: 30206, body: NoticeRecord().Body},
		{name: "3219 QWelfarePanel", mid: 3219, body: QWelfarePanel().Body},
		{name: "6207 TeamInfo", mid: 6207, body: TeamInfo().Body},
		{name: "865 BattleFinishIDs", mid: 865, body: BattleFinishIDs(nil).Body},
		{name: "876 BattleRewardList", mid: 876, body: BattleRewardList(nil).Body},
		{name: "3802 ActivityAllSnapshot", mid: 3802, body: ActivityAllSnapshot(1).Body},
		{name: "5005 TimeLimitedActivityPanel", mid: 5005, body: TimeLimitedActivityPanel().Body},
		{name: "667 ResourcesReward", mid: 667, body: ResourcesReward(nil).Body},
		{name: "7866 CardBattlePanel", mid: 7866, body: CardBattlePanel().Body},
		{name: "7810 CardBattleRoomPanel", mid: 7810, body: CardBattleRoomPanel().Body},
		{name: "8502 LevelSealInfo", mid: 8502, body: LevelSealInfo(player.LevelSeal).Body},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if err := parser.parsePacket(tc.mid, tc.body); err != nil {
				t.Fatalf("packet %d does not match protocol.json: %v", tc.mid, err)
			}
		})
	}
}

func TestTeamInfoEncodesEmptyMembersAsTypedEmptyList(t *testing.T) {
	reader := codec.NewReader(TeamInfo().Body)

	beanHeader, err := reader.ReadShort()
	if err != nil {
		t.Fatalf("read team bean header: %v", err)
	}
	if beanHeader != 6215 {
		t.Fatalf("unexpected team bean header: got %d want %d", beanHeader, 6215)
	}

	if _, err := reader.ReadLong(); err != nil {
		t.Fatalf("read team id: %v", err)
	}
	if _, err := reader.ReadInt(); err != nil {
		t.Fatalf("read team type: %v", err)
	}
	if _, err := reader.ReadInt(); err != nil {
		t.Fatalf("read dungeon id: %v", err)
	}
	if _, err := reader.ReadBool(); err != nil {
		t.Fatalf("read freedomApply: %v", err)
	}
	if _, err := reader.ReadLong(); err != nil {
		t.Fatalf("read fightPowerLimit: %v", err)
	}

	membersHeader, err := reader.ReadShort()
	if err != nil {
		t.Fatalf("read members header: %v", err)
	}
	if membersHeader != -22 {
		t.Fatalf("expected empty members to encode as typed list (-22), got %d", membersHeader)
	}

	membersCount, err := reader.ReadInt()
	if err != nil {
		t.Fatalf("read members count: %v", err)
	}
	if membersCount != 0 {
		t.Fatalf("expected zero team members, got %d", membersCount)
	}

	update, err := reader.ReadBool()
	if err != nil {
		t.Fatalf("read update flag: %v", err)
	}
	if update {
		t.Fatalf("expected update flag false for default TeamInfo")
	}

	if reader.Remaining() != 0 {
		t.Fatalf("unexpected trailing bytes: %d", reader.Remaining())
	}
}

func TestPlayerNameBeanEncodesNestedEmptyListsAsNil(t *testing.T) {
	gameState := state.New()
	player, _ := gameState.Login(1, "local_tester")

	reader := codec.NewReader(MyPlayerInfo(player).Body)

	beanHeader, err := reader.ReadShort()
	if err != nil {
		t.Fatalf("read player mini header: %v", err)
	}
	if beanHeader != beanPlayerMiniVo {
		t.Fatalf("unexpected player mini header: got %d want %d", beanHeader, beanPlayerMiniVo)
	}

	nameHeader, err := reader.ReadShort()
	if err != nil {
		t.Fatalf("read player name header: %v", err)
	}
	if nameHeader != beanPlayerNameBean {
		t.Fatalf("unexpected player name header: got %d want %d", nameHeader, beanPlayerNameBean)
	}

	if _, err := reader.ReadInt(); err != nil {
		t.Fatalf("read server id: %v", err)
	}
	if _, err := reader.ReadLong(); err != nil {
		t.Fatalf("read player id: %v", err)
	}
	if _, err := reader.ReadString(); err != nil {
		t.Fatalf("read player name: %v", err)
	}
	if _, err := reader.ReadInt(); err != nil {
		t.Fatalf("read job: %v", err)
	}

	for idx, label := range []string{"fhTitleBeans", "activeTimesBeans", "godFhList"} {
		header, err := reader.ReadShort()
		if err != nil {
			t.Fatalf("read %s header: %v", label, err)
		}
		if idx == 1 {
			// Skip the rank field that sits between the first two nested lists.
			if _, err := reader.ReadInt(); err != nil {
				t.Fatalf("read title rank: %v", err)
			}
		}
		if header != -1 {
			t.Fatalf("expected %s to encode as nil list (-1), got %d", label, header)
		}
		if idx == 1 {
			// Skip fhAttrList, which also stays nil for compatibility.
			attrHeader, err := reader.ReadShort()
			if err != nil {
				t.Fatalf("read fhAttrList header: %v", err)
			}
			if attrHeader != -1 {
				t.Fatalf("expected fhAttrList to encode as nil list (-1), got %d", attrHeader)
			}
		}
	}
}

func loadProtocolParser(t *testing.T) *protocolParser {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test filename")
	}
	protocolPath := filepath.Join(filepath.Dir(filename), "..", "..", "testdata", "protocol", "protocol.json")
	raw, err := os.ReadFile(protocolPath)
	if err != nil {
		t.Fatalf("read protocol.json: %v", err)
	}

	var spec protocolSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse protocol.json: %v", err)
	}

	defs := make(map[int32][]protocolAttr, len(spec.Cmd))
	for _, entry := range spec.Cmd {
		defs[entry.Mid] = entry.Attr
	}
	return &protocolParser{defs: defs}
}

func (p *protocolParser) parsePacket(mid int32, body []byte) error {
	attrs, ok := p.defs[mid]
	if !ok {
		return fmt.Errorf("missing protocol definition for %d", mid)
	}

	reader := codec.NewReader(body)
	if err := p.parseBody(reader, mid, attrs); err != nil {
		return err
	}
	if reader.Remaining() != 0 {
		return fmt.Errorf("packet %d has %d unread bytes", mid, reader.Remaining())
	}
	return nil
}

func (p *protocolParser) parseBody(reader *codec.Reader, mid int32, attrs []protocolAttr) error {
	for idx, attr := range attrs {
		if err := p.parseField(reader, attr); err != nil {
			return fmt.Errorf("field %d of %d: %w", idx+1, mid, err)
		}
	}
	return nil
}

func (p *protocolParser) parseField(reader *codec.Reader, attr protocolAttr) error {
	switch attr.Type {
	case -2:
		_, err := reader.ReadBool()
		return err
	case -3:
		_, err := reader.ReadByte()
		return err
	case -5:
		_, err := reader.ReadShort()
		return err
	case -6, -14:
		_, err := reader.ReadInt()
		return err
	case -7, -15:
		_, err := reader.ReadLong()
		return err
	case -18:
		_, err := reader.ReadString()
		return err
	case -22:
		return p.parseTypedList(reader, attr.VT)
	default:
		if attr.Type <= 0 {
			return fmt.Errorf("unsupported field type %d", attr.Type)
		}
		return p.parseTypedObject(reader, attr.Type)
	}
}

func (p *protocolParser) parseTypedObject(reader *codec.Reader, typeID int32) error {
	header, err := reader.ReadShort()
	if err != nil {
		return err
	}
	if header == -1 {
		return nil
	}
	if int32(header) != typeID {
		return fmt.Errorf("expected type header %d, got %d", typeID, header)
	}

	attrs, ok := p.defs[typeID]
	if !ok {
		return fmt.Errorf("missing nested protocol definition for %d", typeID)
	}
	return p.parseBody(reader, typeID, attrs)
}

func (p *protocolParser) parseTypedList(reader *codec.Reader, elemType int32) error {
	header, err := reader.ReadShort()
	if err != nil {
		return err
	}
	if header == -1 {
		return nil
	}

	count, err := reader.ReadInt()
	if err != nil {
		return err
	}
	if count < 0 {
		return fmt.Errorf("invalid list size %d", count)
	}
	if count == 0 {
		return nil
	}

	mode, err := reader.ReadByte()
	if err != nil {
		return err
	}
	if mode == 1 {
		sharedType, err := reader.ReadShort()
		if err != nil {
			return err
		}
		if int32(sharedType) != elemType {
			return fmt.Errorf("expected shared element type %d, got %d", elemType, sharedType)
		}
		for i := 0; i < int(count); i++ {
			if err := p.parseListElement(reader, elemType, true); err != nil {
				return fmt.Errorf("list element %d: %w", i, err)
			}
		}
		return nil
	}

	for i := 0; i < int(count); i++ {
		if err := p.parseListElement(reader, elemType, false); err != nil {
			return fmt.Errorf("list element %d: %w", i, err)
		}
	}
	return nil
}

func (p *protocolParser) parseListElement(reader *codec.Reader, elemType int32, bodyOnly bool) error {
	switch elemType {
	case -2:
		_, err := reader.ReadBool()
		return err
	case -3:
		_, err := reader.ReadByte()
		return err
	case -5:
		_, err := reader.ReadShort()
		return err
	case -6, -14:
		_, err := reader.ReadInt()
		return err
	case -7, -15:
		_, err := reader.ReadLong()
		return err
	case -18:
		_, err := reader.ReadString()
		return err
	default:
		if elemType <= 0 {
			return fmt.Errorf("unsupported list element type %d", elemType)
		}
		attrs, ok := p.defs[elemType]
		if !ok {
			return fmt.Errorf("missing nested protocol definition for list element %d", elemType)
		}
		if bodyOnly {
			return p.parseBody(reader, elemType, attrs)
		}
		return p.parseTypedObject(reader, elemType)
	}
}
