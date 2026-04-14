package state

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	defaultProtocolVersion = "2.38.8"
	playerIDBase           = int64(187568100000000000)
	mailIDBase             = int64(287568100000000000)
	localGoldMailItemID    = int32(1001001)
	localDiamondMailItemID = int32(1001002)
)

type Position struct {
	X int32
	Y int32
	Z int32
}

type NotificationSetting struct {
	ConfigID int32 `json:"configId"`
	Open     bool  `json:"open"`
}

type FunctionOpenTime struct {
	FunctionID    int32 `json:"functionId"`
	FirstOpenTime int64 `json:"firstOpenTime"`
}

type GameSetState struct {
	StaminaRecover         bool `json:"staminaRecover"`
	ShopRefresh            bool `json:"shopRefresh"`
	StaminaLargess         bool `json:"staminaLargess"`
	SimpleModel            bool `json:"simpleModel"`
	BulletChat             bool `json:"bulletChat"`
	HostBulletChat         bool `json:"hostBulletChat"`
	Voice                  bool `json:"voice"`
	BattleEndRecoverLineup bool `json:"battleEndRecoverLineup"`
	QuickLineup            bool `json:"quickLineup"`
	BattleEasy             bool `json:"battleEasy"`
}

type CurrencyState struct {
	Gold         int64 `json:"gold"`
	Diamond      int64 `json:"diamond"`
	BoundDiamond int64 `json:"boundDiamond"`
	Stamina      int64 `json:"stamina"`
}

type CurrencyBuyState struct {
	BuyType int32 `json:"buyType"`
	Count   int32 `json:"count"`
}

type AttributeState struct {
	Type  int32 `json:"type"`
	Value int64 `json:"value"`
}

type ItemState struct {
	ID        int64  `json:"id"`
	Prototype int32  `json:"prototype"`
	Num       int64  `json:"num"`
	Bound     bool   `json:"bound"`
	Level     int32  `json:"level"`
	Star      int32  `json:"star"`
	Position  int32  `json:"position"`
	Kind      string `json:"kind"`
}

type CardState struct {
	ID               int64            `json:"id"`
	Prototype        int32            `json:"prototype"`
	Level            int32            `json:"level"`
	LevelExp         int64            `json:"levelExp"`
	Star             int32            `json:"star"`
	MiniStar         int32            `json:"miniStar"`
	TitleLevel       int32            `json:"titleLevel"`
	Quality          int32            `json:"quality"`
	FightPower       int64            `json:"fightPower"`
	TalentPointMax   int32            `json:"talentPointMax"`
	Appearance       int32            `json:"appearance"`
	CardAdvancedStar int32            `json:"cardAdvancedStar"`
	EvolutionID      int32            `json:"evolutionId"`
	EvoCoreActive    bool             `json:"evoCoreActive"`
	EvoCoreLevel     int32            `json:"evoCoreLevel"`
	SPPHeadFrame     int32            `json:"sppHeadFrame"`
	MainAppendPos    []int32          `json:"mainAppendPos"`
	Skills           []int32          `json:"skills"`
	Attributes       []AttributeState `json:"attributes"`
}

type LineupState struct {
	LineupID               int32   `json:"lineupId"`
	FormationType          int32   `json:"formationType"`
	LineupName             string  `json:"lineupName"`
	SoulRingSet            bool    `json:"soulRingSet"`
	SyncDefault            bool    `json:"syncDefault"`
	CardIDs                []int64 `json:"cardIds"`
	FightPower             int64   `json:"fightPower"`
	Modify                 bool    `json:"modify"`
	DivineArtifactType     int32   `json:"divineArtifactType"`
	ChooseSkillList        []int32 `json:"chooseSkillList"`
	SoulBoneAndGodEquipSet bool    `json:"soulBoneAndGodEquipSet"`
	EmotionGodHasInit      bool    `json:"emotionGodHasInit"`
	DestinySystemHole      int32   `json:"destinySystemHole"`
}

type SoulLinkHoleState struct {
	Hole            int32 `json:"hole"`
	SoulLinkID      int64 `json:"soulLinkId"`
	LastOperateTime int64 `json:"lastOperateTime"`
	CDLevel         int32 `json:"cdLevel"`
}

type SoulLinkChannelState struct {
	Position       int32               `json:"position"`
	MainSoulLinkID int64               `json:"mainSoulLinkId"`
	UnlockNum      int32               `json:"unlockNum"`
	CostUnlockNum  int32               `json:"costUnlockNum"`
	Holes          []SoulLinkHoleState `json:"holes"`
}

type LevelSealState struct {
	PhysicalPower int32 `json:"physicalPower"`
	Level         int32 `json:"level"`
}

type XianniState struct {
	OpenTime       int64   `json:"openTime"`
	CloseTime      int64   `json:"closeTime"`
	ProgressAwards []int32 `json:"progressAwards"`
}

type Player struct {
	ServerID         int32
	Account          string
	PlayerID         int64
	Name             string
	Job              int32
	Level            int32
	FightPower       int64
	BraceFightPower  int64
	Exp              int64
	ChangeNameCount  int32
	FollowEffect     int32
	PetShow          int32
	RoleActiveID     int32
	ActiveHeadFrame  int32
	GMGodType        int32
	SceneMapID       int32
	SceneLineID      int32
	ScenePosition    Position
	SceneDirection   Position
	CreatedAtMillis  int64
	ClientData       map[int32]string
	Mails            []*Mail
	Notification     []NotificationSetting
	FunctionOpenIDs  []int32
	FunctionOpenTime []FunctionOpenTime
	GameSet          GameSetState
	Currency         CurrencyState
	CurrencyBuys     []CurrencyBuyState
	Items            []ItemState
	Cards            []CardState
	Lineups          []LineupState
	LevelSeal        LevelSealState
	SoulLinks        []SoulLinkChannelState
	Xianni           XianniState
	LastReloginToken string
	MapLoaded        bool
	FirstMoveLogged  bool
}

type Mail struct {
	ID          int64
	Title       string
	Content     string
	Read        bool
	Rewarded    bool
	ItemProtoID int32
	ItemCount   int32
	SendAt      int64
	ExpireAt    int64
}

type ChatMessage struct {
	ChatType   int32
	TargetID   int64
	NoticeID   int32
	ClientLink string
	Strings    []string
	Hides      []string
	Ints       []int32
	Param      string
	FaceEmoji  int32
	SenderID   int64
	SenderName string
	SentAt     int64
}

type Storage interface {
	MaxIDs() (int64, int64, error)
	LoadPlayer(account string) (*Player, error)
	SavePlayer(player *Player) error
	LoadChatHistory(limit int) ([]ChatMessage, error)
	AppendChat(msg ChatMessage) error
}

type State struct {
	mu              sync.Mutex
	protocolVersion string
	protocolJSON    string
	nextPlayerID    int64
	nextMailID      int64
	playersByAcct   map[string]*Player
	chatHistory     []ChatMessage
	store           Storage
}

func New() *State {
	return NewWithStorage(nil)
}

func NewWithStorage(store Storage) *State {
	s := &State{
		protocolVersion: defaultProtocolVersion,
		protocolJSON:    loadProtocolJSON(),
		nextPlayerID:    playerIDBase,
		nextMailID:      mailIDBase,
		playersByAcct:   make(map[string]*Player),
		chatHistory:     make([]ChatMessage, 0, 32),
		store:           store,
	}

	if store != nil {
		if playerID, mailID, err := store.MaxIDs(); err == nil {
			if playerID > s.nextPlayerID {
				s.nextPlayerID = playerID
			}
			if mailID > s.nextMailID {
				s.nextMailID = mailID
			}
		} else {
			slog.Warn("load storage counters failed", "err", err)
		}
		if history, err := store.LoadChatHistory(50); err == nil {
			s.chatHistory = history
		} else {
			slog.Warn("load storage chat history failed", "err", err)
		}
	}

	return s
}

func (s *State) ProtocolInfo() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.protocolVersion, s.protocolJSON
}

func (s *State) Login(serverID int32, account string) (*Player, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if account == "" {
		account = "local_tester"
	}

	player, ok := s.playersByAcct[account]
	if !ok {
		player = s.loadPlayerLocked(account)
		if player != nil {
			ok = true
			s.playersByAcct[account] = player
		}
	}
	if !ok {
		player = s.newPlayerLocked(serverID, account)
		s.playersByAcct[account] = player
	}

	s.ensurePlayerDefaultsLocked(player)
	player.ServerID = serverID
	player.LastReloginToken = account + "-local-token"
	player.MapLoaded = false
	player.FirstMoveLogged = false
	s.savePlayerLocked(player)
	return clonePlayer(player), !ok
}

func (s *State) ByAccount(account string) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		player = s.loadPlayerLocked(account)
		if player != nil {
			s.playersByAcct[account] = player
		}
	}
	return clonePlayer(player)
}

func (s *State) UpsertClientData(account string, key int32, value string) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	player.ClientData[key] = value
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) QueryClientData(account string) *Player {
	return s.ByAccount(account)
}

func (s *State) SetPlayerName(account string, name string) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	if name != "" {
		player.Name = name
	}
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) Move(account string, current Position, destination Position) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	player.ScenePosition = destination
	player.SceneDirection = Position{
		X: destination.X - current.X,
		Y: destination.Y - current.Y,
		Z: destination.Z - current.Z,
	}
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) ChangeMap(account string, mapID int32, lineID int32) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	player.SceneMapID = mapID
	if lineID > 0 {
		player.SceneLineID = lineID
	} else {
		player.SceneLineID = 1
	}
	player.MapLoaded = false
	player.FirstMoveLogged = false
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) Stop(account string, current Position, direction Position) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	player.ScenePosition = current
	player.SceneDirection = direction
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) Jump(account string, current Position) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	player.ScenePosition = current
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) Mails(account string) []*Mail {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	return cloneMails(player.Mails)
}

func (s *State) ReadMail(account string, mailID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return
	}
	for _, mail := range player.Mails {
		if mail.ID == mailID {
			mail.Read = true
			s.savePlayerLocked(player)
			return
		}
	}
}

func (s *State) RewardMails(account string, mailIDs []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return
	}
	for _, mailID := range mailIDs {
		for _, mail := range player.Mails {
			if mail.ID == mailID {
				if !mail.Rewarded {
					s.applyMailRewardLocked(player, mail)
				}
				mail.Read = true
				mail.Rewarded = true
			}
		}
	}
	s.savePlayerLocked(player)
}

func (s *State) RemoveMails(account string, mailIDs []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return
	}
	remaining := make([]*Mail, 0, len(player.Mails))
	for _, mail := range player.Mails {
		keep := true
		for _, mailID := range mailIDs {
			if mail.ID == mailID {
				keep = false
				break
			}
		}
		if keep {
			remaining = append(remaining, mail)
		}
	}
	player.Mails = remaining
	s.savePlayerLocked(player)
}

func (s *State) MarkMapLoaded(account string, mapID int32) *Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil
	}
	if mapID != 0 {
		player.SceneMapID = mapID
	}
	player.MapLoaded = true
	s.savePlayerLocked(player)
	return clonePlayer(player)
}

func (s *State) MarkFirstMove(account string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return false
	}
	if player.FirstMoveLogged {
		return false
	}
	player.FirstMoveLogged = true
	return true
}

func (s *State) AddChat(account string, msg ChatMessage) (*Player, ChatMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.playersByAcct[account]
	if player == nil {
		return nil, ChatMessage{}
	}
	msg.SenderID = player.PlayerID
	msg.SenderName = player.Name
	msg.SentAt = time.Now().UnixMilli()
	s.chatHistory = append(s.chatHistory, msg)
	if len(s.chatHistory) > 50 {
		s.chatHistory = append([]ChatMessage(nil), s.chatHistory[len(s.chatHistory)-50:]...)
	}
	if s.store != nil {
		if err := s.store.AppendChat(msg); err != nil {
			slog.Warn("append chat to storage failed", "account", account, "err", err)
		}
	}
	return clonePlayer(player), msg
}

func (s *State) ChatHistory() []ChatMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	history := make([]ChatMessage, len(s.chatHistory))
	copy(history, s.chatHistory)
	return history
}

func (s *State) newPlayerLocked(serverID int32, account string) *Player {
	s.nextPlayerID++
	now := time.Now().UnixMilli()
	player := &Player{
		ServerID:        serverID,
		Account:         account,
		PlayerID:        s.nextPlayerID,
		Name:            "本地唐三",
		Job:             1,
		Level:           20,
		FightPower:      8888,
		BraceFightPower: 8888,
		Exp:             18888,
		ChangeNameCount: 1,
		FollowEffect:    1001,
		PetShow:         0,
		RoleActiveID:    0,
		ActiveHeadFrame: 0,
		GMGodType:       0,
		SceneMapID:      1001,
		SceneLineID:     1,
		ScenePosition:   Position{X: 120, Y: 0, Z: 88},
		SceneDirection:  Position{X: 0, Y: 0, Z: 1},
		CreatedAtMillis: now,
		ClientData: map[int32]string{
			1: "localstack",
			2: "1",
		},
		Notification: []NotificationSetting{
			{ConfigID: 1, Open: true},
			{ConfigID: 2, Open: true},
			{ConfigID: 3, Open: false},
		},
		FunctionOpenIDs: []int32{1, 2, 3, 4, 5},
		FunctionOpenTime: []FunctionOpenTime{
			{FunctionID: 1, FirstOpenTime: now},
			{FunctionID: 2, FirstOpenTime: now},
		},
		GameSet: GameSetState{
			StaminaRecover: true,
			ShopRefresh:    true,
			Voice:          true,
		},
		Currency: CurrencyState{
			Gold:         188888,
			Diamond:      2888,
			BoundDiamond: 0,
			Stamina:      120,
		},
		LevelSeal: LevelSealState{
			PhysicalPower: 120,
			Level:         20,
		},
		Xianni: XianniState{
			OpenTime:       now,
			CloseTime:      now + int64((24*time.Hour)/time.Millisecond),
			ProgressAwards: []int32{},
		},
		LastReloginToken: account + "-local-token",
	}

	player.Mails = []*Mail{
		s.newMailLocked("欢迎来到本地服", "这是一封用于联调邮件与领奖链路的测试邮件。", 1001001, 20),
		s.newMailLocked("世界频道已开启", "现在可以直接测试世界聊天、邮件读取和附件领取。", 1001002, 5),
	}
	return player
}

func (s *State) newMailLocked(title string, content string, itemProtoID int32, itemCount int32) *Mail {
	s.nextMailID++
	now := time.Now()
	return &Mail{
		ID:          s.nextMailID,
		Title:       title,
		Content:     content,
		ItemProtoID: itemProtoID,
		ItemCount:   itemCount,
		SendAt:      now.UnixMilli(),
		ExpireAt:    now.Add(7 * 24 * time.Hour).UnixMilli(),
	}
}

func (s *State) loadPlayerLocked(account string) *Player {
	if s.store == nil {
		return nil
	}
	player, err := s.store.LoadPlayer(account)
	if err != nil {
		slog.Warn("load player from storage failed", "account", account, "err", err)
		return nil
	}
	return player
}

func (s *State) savePlayerLocked(player *Player) {
	if s.store == nil || player == nil {
		return
	}
	if err := s.store.SavePlayer(player); err != nil {
		slog.Warn("save player to storage failed", "account", player.Account, "player_id", player.PlayerID, "err", err)
	}
}

func (s *State) applyMailRewardLocked(player *Player, mail *Mail) {
	if player == nil || mail == nil {
		return
	}

	switch mail.ItemProtoID {
	case localGoldMailItemID:
		player.Currency.Gold += int64(mail.ItemCount) * 1000
	case localDiamondMailItemID:
		player.Currency.Diamond += int64(mail.ItemCount) * 10
	}
}

func (s *State) ensurePlayerDefaultsLocked(player *Player) {
	if player == nil {
		return
	}

	now := time.Now().UnixMilli()
	if player.CreatedAtMillis == 0 {
		player.CreatedAtMillis = now
	}
	if player.ClientData == nil {
		player.ClientData = map[int32]string{}
	}
	if len(player.ClientData) == 0 {
		player.ClientData[1] = "localstack"
		player.ClientData[2] = "1"
	}
	if len(player.Notification) == 0 {
		player.Notification = []NotificationSetting{
			{ConfigID: 1, Open: true},
			{ConfigID: 2, Open: true},
			{ConfigID: 3, Open: false},
		}
	}
	if len(player.FunctionOpenIDs) == 0 {
		player.FunctionOpenIDs = []int32{1, 2, 3, 4, 5}
	}
	if len(player.FunctionOpenTime) == 0 {
		player.FunctionOpenTime = []FunctionOpenTime{
			{FunctionID: 1, FirstOpenTime: player.CreatedAtMillis},
			{FunctionID: 2, FirstOpenTime: player.CreatedAtMillis},
		}
	}
	if player.GameSet == (GameSetState{}) {
		player.GameSet = GameSetState{
			StaminaRecover: true,
			ShopRefresh:    true,
			Voice:          true,
		}
	}
	if player.Currency == (CurrencyState{}) {
		player.Currency = CurrencyState{
			Gold:         188888,
			Diamond:      2888,
			BoundDiamond: 0,
			Stamina:      120,
		}
	}
	if player.LevelSeal == (LevelSealState{}) {
		player.LevelSeal = LevelSealState{
			PhysicalPower: int32(player.Currency.Stamina),
			Level:         player.Level,
		}
	}
	if player.CurrencyBuys == nil {
		player.CurrencyBuys = []CurrencyBuyState{
			{BuyType: 1, Count: 0},
			{BuyType: 2, Count: 0},
		}
	}
	if len(player.Items) == 0 {
		player.Items = []ItemState{
			{
				ID:        player.PlayerID*100 + 1,
				Prototype: localGoldMailItemID,
				Num:       188,
				Bound:     true,
				Level:     0,
				Star:      0,
				Position:  1,
				Kind:      "item",
			},
			{
				ID:        player.PlayerID*100 + 2,
				Prototype: localDiamondMailItemID,
				Num:       28,
				Bound:     true,
				Level:     0,
				Star:      0,
				Position:  2,
				Kind:      "item",
			},
		}
	}
	if len(player.Cards) == 0 {
		player.Cards = defaultCardsLocked(player)
	}
	for i := range player.Cards {
		if player.Cards[i].MainAppendPos == nil {
			player.Cards[i].MainAppendPos = []int32{}
		}
		if player.Cards[i].Skills == nil {
			player.Cards[i].Skills = []int32{}
		}
		if player.Cards[i].Attributes == nil {
			player.Cards[i].Attributes = []AttributeState{}
		}
	}
	if len(player.SoulLinks) == 0 {
		player.SoulLinks = defaultSoulLinksLocked(player)
	}
	if len(player.Lineups) == 0 {
		player.Lineups = defaultLineupsLocked(player)
	}
	for i := range player.SoulLinks {
		if player.SoulLinks[i].Holes == nil {
			player.SoulLinks[i].Holes = []SoulLinkHoleState{}
		}
	}
	for i := range player.Lineups {
		if player.Lineups[i].CardIDs == nil {
			player.Lineups[i].CardIDs = []int64{}
		}
		if player.Lineups[i].ChooseSkillList == nil {
			player.Lineups[i].ChooseSkillList = []int32{}
		}
		if player.Lineups[i].FightPower == 0 {
			player.Lineups[i].FightPower = lineupFightPowerLocked(player, player.Lineups[i].CardIDs)
		}
	}
	if player.Xianni.OpenTime == 0 && player.Xianni.CloseTime == 0 && len(player.Xianni.ProgressAwards) == 0 {
		player.Xianni = XianniState{
			OpenTime:       player.CreatedAtMillis,
			CloseTime:      player.CreatedAtMillis + int64((24*time.Hour)/time.Millisecond),
			ProgressAwards: []int32{},
		}
	}
	if player.Xianni.ProgressAwards == nil {
		player.Xianni.ProgressAwards = []int32{}
	}
}

func defaultSoulLinksLocked(player *Player) []SoulLinkChannelState {
	now := time.Now().UnixMilli()
	channels := make([]SoulLinkChannelState, 0, 3)
	for channel := int32(1); channel <= 3; channel++ {
		holes := make([]SoulLinkHoleState, 0, 4)
		for hole := int32(1); hole <= 4; hole++ {
			holes = append(holes, SoulLinkHoleState{
				Hole:            hole,
				SoulLinkID:      0,
				LastOperateTime: now,
				CDLevel:         0,
			})
		}
		channels = append(channels, SoulLinkChannelState{
			Position:       channel,
			MainSoulLinkID: 0,
			UnlockNum:      2 + channel - 1,
			CostUnlockNum:  0,
			Holes:          holes,
		})
	}
	return channels
}

func defaultCardsLocked(player *Player) []CardState {
	prototypes := []int32{1101, 1102, 1103, 1104, 1105, 1106}
	cards := make([]CardState, 0, len(prototypes))
	for idx, prototype := range prototypes {
		level := player.Level - int32(idx/2)
		if level < 1 {
			level = 1
		}
		fightPower := int64(1800 - idx*120)
		cards = append(cards, CardState{
			ID:               player.PlayerID*1000 + int64(idx) + 1,
			Prototype:        prototype,
			Level:            level,
			LevelExp:         int64(level) * 100,
			Star:             4,
			MiniStar:         0,
			TitleLevel:       10,
			Quality:          5,
			FightPower:       fightPower,
			TalentPointMax:   12,
			Appearance:       prototype,
			CardAdvancedStar: 0,
			EvolutionID:      0,
			EvoCoreActive:    false,
			EvoCoreLevel:     0,
			SPPHeadFrame:     0,
			MainAppendPos:    []int32{},
			Skills:           []int32{10001 + int32(idx), 10101 + int32(idx)},
			Attributes: []AttributeState{
				{Type: 1, Value: 8000 + int64(idx)*300},
				{Type: 2, Value: 1200 + int64(idx)*80},
			},
		})
	}
	return cards
}

func defaultLineupsLocked(player *Player) []LineupState {
	cardIDs := make([]int64, 0, len(player.Cards))
	for idx, card := range player.Cards {
		if idx >= 6 {
			break
		}
		cardIDs = append(cardIDs, card.ID)
	}

	lineup := LineupState{
		LineupID:               1,
		FormationType:          1,
		LineupName:             "默认阵容",
		SoulRingSet:            false,
		SyncDefault:            true,
		CardIDs:                cardIDs,
		FightPower:             lineupFightPowerLocked(player, cardIDs),
		Modify:                 false,
		DivineArtifactType:     0,
		ChooseSkillList:        []int32{},
		SoulBoneAndGodEquipSet: false,
		EmotionGodHasInit:      true,
		DestinySystemHole:      0,
	}

	return []LineupState{lineup}
}

func lineupFightPowerLocked(player *Player, cardIDs []int64) int64 {
	if player == nil {
		return 0
	}
	fightPower := int64(0)
	for _, cardID := range cardIDs {
		for _, card := range player.Cards {
			if card.ID == cardID {
				fightPower += card.FightPower
				break
			}
		}
	}
	return fightPower
}

func clonePlayer(player *Player) *Player {
	if player == nil {
		return nil
	}
	clone := *player
	clone.ClientData = make(map[int32]string, len(player.ClientData))
	for key, value := range player.ClientData {
		clone.ClientData[key] = value
	}
	clone.Mails = cloneMails(player.Mails)
	clone.Notification = append([]NotificationSetting(nil), player.Notification...)
	clone.FunctionOpenIDs = append([]int32(nil), player.FunctionOpenIDs...)
	clone.FunctionOpenTime = append([]FunctionOpenTime(nil), player.FunctionOpenTime...)
	clone.CurrencyBuys = append([]CurrencyBuyState(nil), player.CurrencyBuys...)
	clone.Items = append([]ItemState(nil), player.Items...)
	clone.Cards = make([]CardState, 0, len(player.Cards))
	for _, card := range player.Cards {
		copied := card
		copied.MainAppendPos = append([]int32(nil), card.MainAppendPos...)
		copied.Skills = append([]int32(nil), card.Skills...)
		copied.Attributes = append([]AttributeState(nil), card.Attributes...)
		clone.Cards = append(clone.Cards, copied)
	}
	clone.SoulLinks = make([]SoulLinkChannelState, 0, len(player.SoulLinks))
	for _, channel := range player.SoulLinks {
		copied := channel
		copied.Holes = append([]SoulLinkHoleState(nil), channel.Holes...)
		clone.SoulLinks = append(clone.SoulLinks, copied)
	}
	clone.Lineups = make([]LineupState, 0, len(player.Lineups))
	for _, lineup := range player.Lineups {
		copied := lineup
		copied.CardIDs = append([]int64(nil), lineup.CardIDs...)
		copied.ChooseSkillList = append([]int32(nil), lineup.ChooseSkillList...)
		clone.Lineups = append(clone.Lineups, copied)
	}
	clone.Xianni.ProgressAwards = append([]int32(nil), player.Xianni.ProgressAwards...)
	return &clone
}

func cloneMails(mails []*Mail) []*Mail {
	cloned := make([]*Mail, 0, len(mails))
	for _, mail := range mails {
		copyMail := *mail
		cloned = append(cloned, &copyMail)
	}
	return cloned
}

func loadProtocolJSON() string {
	path := filepath.Join("testdata", "protocol", "protocol.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return `{"version":"` + defaultProtocolVersion + `","cmd":[]}`
	}
	return string(raw)
}
