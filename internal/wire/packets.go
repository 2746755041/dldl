package wire

import (
	"sort"
	"strconv"
	"time"

	"dldlserver/internal/gateway/codec"
	"dldlserver/internal/gateway/router"
	"dldlserver/internal/state"
)

const (
	beanNotificationVo                int16 = 82
	beanSelectRoleVo                  int16 = 110
	beanPointBean                     int16 = 206
	beanVisibleObjectDisappearBean    int16 = 212
	beanOtherPlayerBean               int16 = 210
	beanItemMapBean                   int16 = 2004
	beanMonsterBean                   int16 = 701
	beanNpcBean                       int16 = 1104
	beanPlayerNameBean                int16 = 626
	beanClientDataVo                  int16 = 640
	beanPlayerNameHeadBean            int16 = 645
	beanPlayerBriefVo                 int16 = 647
	beanPlayerMiniVo                  int16 = 657
	beanFunctionFirstOpenTime         int16 = 1411
	beanItemBean                      int16 = 1603
	beanItemConfigBean                int16 = 1615
	beanItemUseNumBean                int16 = 1628
	beanItemRemoveNumBean             int16 = 1634
	beanAcceptPlayerGiftBean          int16 = 1647
	beanItemGiftPrototypeBean         int16 = 1653
	beanPlayerGiftRecordBean          int16 = 1655
	beanItemMuseumBean                int16 = 1611
	beanItemIconBean                  int16 = 1613
	beanMailBean                      int16 = 2704
	beanMailGlobalBean                int16 = 2711
	beanChatPlayerBean                int16 = 2511
	beanChatBean                      int16 = 2532
	beanPrivateChatPlayerBean         int16 = 2545
	beanLineupReferenceBean           int16 = 2544
	beanChatHistoryBean               int16 = 2540
	beanCardBean                      int16 = 2103
	beanCardBriefVo                   int16 = 2151
	beanLineupVo                      int16 = 2174
	beanCardLineupVo                  int16 = 2175
	beanGameSetInfo                   int16 = 2204
	beanBattleSetEffectsBean          int16 = 2216
	beanAttributeVo                   int16 = 1003
	beanIntKeyLongValueBean           int16 = 2221
	beanCurrencyInfo                  int16 = 2303
	beanCurrencyBuyInfo               int16 = 2305
	beanCurrencyTimeLimitInfo         int16 = 2318
	beanSoulRingBean                  int16 = 2913
	beanSoulBoneVo                    int16 = 3504
	beanTalentPointVo                 int16 = 5409
	beanHiddenWeaponVo                int16 = 10701
	beanGodEquipmentBean              int16 = 12501
	beanCardEvoSkillBean              int16 = 16104
	beanCardEvoCoreHoleBean           int16 = 16123
	beanMasterBean                    int16 = 2150
	beanSoulLinkVo                    int16 = 2173
	beanTeamMemberVo                  int16 = 6208
	beanTeamVo                        int16 = 6215
	beanCardBattleRoomSetVo           int16 = 7803
	beanCardBattleWatchPositionVo     int16 = 7820
	beanCardBattlePkPlayerVo          int16 = 7826
	beanCardBattleWatchParamVo        int16 = 7838
	beanSoulGhostBean                 int16 = 21701
	beanMonsterOriginBean             int16 = 22401
	beanSoulCoreVo                    int16 = 22604
	beanDeitiesRuleVo                 int16 = 25401
	beanXianNiBean                    int16 = 24904
	beanSoulLinkBean                  int16 = 2169
	beanSoulLinkHoleBean              int16 = 2171
	beanWholePeopleTitleBriefBean     int16 = 9412
	beanGrandTournamentTitleBriefBean int16 = 23583
)

const (
	currencyTypeGold         int32 = 1
	currencyTypeDiamond      int32 = 2
	currencyTypeBoundDiamond int32 = 3
	currencyTypeStamina      int32 = 4
)

func ProtocolUpdate(version string, protocolJSON string) router.Packet {
	return buildPacket(108, func(w *codec.Writer) {
		w.WriteString(version)
		w.WriteString(protocolJSON)
	})
}

func NotificationPanel(settings []state.NotificationSetting) router.Packet {
	return buildPacket(84, func(w *codec.Writer) {
		writeBeanListHeader(w, beanNotificationVo, len(settings))
		for _, setting := range settings {
			writeNotificationVoBody(w, setting)
		}
	})
}

func AccountLogin(player *state.Player, created bool) router.Packet {
	return buildPacket(105, func(w *codec.Writer) {
		writeSelectRoleVo(w, player)
		w.WriteBool(created)
		w.WriteString(player.LastReloginToken)
	})
}

func AccountReLogin(reLoginToken string) router.Packet {
	return buildPacket(106, func(w *codec.Writer) {
		w.WriteBool(false)
		w.WriteString(reLoginToken)
	})
}

func CreateRole(player *state.Player) router.Packet {
	return buildPacket(639, func(w *codec.Writer) {
		writeSelectRoleVo(w, player)
	})
}

func MyPlayerInfo(player *state.Player) router.Packet {
	return buildPacket(602, func(w *codec.Writer) {
		writePlayerMiniVo(w, player)
		w.WriteLong(player.Exp)
		w.WriteBool(true)
		w.WriteLong(player.CreatedAtMillis)
		w.WriteInt(player.ChangeNameCount)
		w.WriteBool(true)
		w.WriteInt(player.PetShow)
		w.WriteInt(player.FollowEffect)
		w.WriteInt(player.GMGodType)
		w.WriteInt(player.RoleActiveID)
		w.WriteInt(player.ActiveHeadFrame)
		w.WriteInt(0)
	})
}

func ClientData(player *state.Player) router.Packet {
	return buildPacket(642, func(w *codec.Writer) {
		entries := make([]clientDataEntry, 0, len(player.ClientData))
		for key, value := range player.ClientData {
			entries = append(entries, clientDataEntry{Key: key, Value: value})
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Key < entries[j].Key
		})
		writeClientDataList(w, entries)
	})
}

func PlayerHeart(clientTime int64) router.Packet {
	serverTime := time.Now().UnixMilli()
	return buildPacket(604, func(w *codec.Writer) {
		w.WriteLong(serverTime)
		w.WriteLong(clientTime)
	})
}

func PlayerCommonInfo() router.Packet {
	return buildPacket(678, func(w *codec.Writer) {
		// Use the most conservative state: no pending rewards or manual claims.
		w.WriteInt(2)
		w.WriteBool(true)
		w.WriteIntList(nil)
	})
}

func PlayerBattleBrief(player *state.Player) router.Packet {
	return buildPacket(696, func(w *codec.Writer) {
		writePlayerBriefVo(w, player)
		cards := defaultFormationCards(player)
		writeBeanListHeader(w, beanCardBriefVo, len(cards))
		for _, card := range cards {
			writeCardBriefVoBody(w, card)
		}
	})
}

func MapEnter(player *state.Player) router.Packet {
	return buildPacket(203, func(w *codec.Writer) {
		w.WriteInt(player.SceneMapID)
		w.WriteInt(player.SceneLineID)
		w.WriteInt(player.ScenePosition.X)
		w.WriteInt(player.ScenePosition.Y)
		w.WriteInt(player.ScenePosition.Z)
		w.WriteInt(player.SceneDirection.X)
		w.WriteInt(player.SceneDirection.Y)
		w.WriteInt(player.SceneDirection.Z)
		w.WriteBool(false)
	})
}

func MapVisibleObjectsEmpty() router.Packet {
	return buildPacket(225, func(w *codec.Writer) {
		writeBeanListHeader(w, beanOtherPlayerBean, 0)
		writeBeanListHeader(w, beanMonsterBean, 0)
		writeBeanListHeader(w, beanNpcBean, 0)
		writeBeanListHeader(w, beanItemMapBean, 0)
		writeBeanListHeader(w, beanVisibleObjectDisappearBean, 0)
	})
}

func MapJump(playerID int64, hitBlock bool) router.Packet {
	return buildPacket(202, func(w *codec.Writer) {
		w.WriteLong(playerID)
		w.WriteShort(1)
		w.WriteBool(hitBlock)
	})
}

func MapRun(playerID int64, current state.Position, destination state.Position) router.Packet {
	return buildPacket(208, func(w *codec.Writer) {
		w.WriteLong(playerID)
		writePointBody(w, current)
		writePointBody(w, destination)
	})
}

func MapStop(playerID int64, destination state.Position) router.Packet {
	return buildPacket(217, func(w *codec.Writer) {
		w.WriteLong(playerID)
		writePointBody(w, destination)
	})
}

func MapFly(playerID int64, current state.Position, destination state.Position) router.Packet {
	return buildPacket(222, func(w *codec.Writer) {
		w.WriteLong(playerID)
		writePointBody(w, current)
		writePointBody(w, destination)
	})
}

func NpcAnswerInfo() router.Packet {
	return buildPacket(1111, func(w *codec.Writer) {
		writeEmptyIntListFromList(w)
	})
}

func PlayerNpcInfo() router.Packet {
	return buildPacket(1113, func(w *codec.Writer) {
		writeEmptyIntListFromList(w)
	})
}

func FunctionInfos(openIDs []int32, openTimes []state.FunctionOpenTime) router.Packet {
	return buildPacket(1402, func(w *codec.Writer) {
		w.WriteIntList(openIDs)
		writeBeanListHeader(w, beanFunctionFirstOpenTime, len(openTimes))
		for _, openTime := range openTimes {
			writeFunctionFirstOpenTimeBody(w, openTime)
		}
	})
}

func ItemUseNums() router.Packet {
	return buildPacket(1630, func(w *codec.Writer) {
		writeTypedEmptyBeanList(w, beanItemUseNumBean)
		writeTypedEmptyBeanList(w, beanItemUseNumBean)
		writeTypedEmptyBeanList(w, beanItemUseNumBean)
	})
}

func ItemRemoveNums() router.Packet {
	return buildPacket(1635, func(w *codec.Writer) {
		writeBeanListHeader(w, beanItemRemoveNumBean, 0)
	})
}

func PandoraConfigs() router.Packet {
	return buildPacket(1639, func(w *codec.Writer) {
		writeBeanListHeader(w, beanItemConfigBean, 0)
	})
}

func ItemTypePeriodPanel() router.Packet {
	return buildPacket(1643, func(w *codec.Writer) {
		writeBeanListHeader(w, beanIntKeyLongValueBean, 0)
	})
}

func ItemGiftPanel() router.Packet {
	return buildPacket(1645, func(w *codec.Writer) {
		writeBeanListHeader(w, beanItemGiftPrototypeBean, 0)
		writeBeanListHeader(w, beanAcceptPlayerGiftBean, 0)
		writeBeanListHeader(w, beanPlayerGiftRecordBean, 0)
	})
}

func TaskPanel() router.Packet {
	return buildPacket(905, func(w *codec.Writer) {
		writeEmptyBeanList(w)
		writeEmptyBeanList(w)
	})
}

func BagMessage(items []state.ItemState) router.Packet {
	return buildPacket(1602, func(w *codec.Writer) {
		writeBeanListHeader(w, beanItemBean, len(items))
		for _, item := range items {
			writeItemBeanStateBody(w, item)
		}
		writeBeanHeader(w, 1633)
		writeEmptyIntListFromList(w)
	})
}

func CardBag(player *state.Player) router.Packet {
	return buildPacket(2102, func(w *codec.Writer) {
		writeBeanListHeader(w, beanCardBean, len(player.Cards))
		for _, card := range player.Cards {
			writeCardBeanBody(w, card)
		}
		writeEmptyIntListFromList(w)
	})
}

func LineupList(player *state.Player) router.Packet {
	return buildPacket(2186, func(w *codec.Writer) {
		writeBeanListHeader(w, beanLineupVo, len(player.Lineups))
		for _, lineup := range player.Lineups {
			writeLineupVoBody(w, player, lineup)
		}
		w.WriteBool(true)
	})
}

func GameSetInfo(gs state.GameSetState) router.Packet {
	return buildPacket(2203, func(w *codec.Writer) {
		writeBeanHeader(w, beanGameSetInfo)
		writeGameSetInfoBody(w, gs)
	})
}

func CurrencyInfo(player *state.Player) router.Packet {
	return buildPacket(2302, func(w *codec.Writer) {
		type currencyEntry struct {
			Type  int32
			Value int64
		}
		entries := []currencyEntry{
			{Type: currencyTypeGold, Value: player.Currency.Gold},
			{Type: currencyTypeDiamond, Value: player.Currency.Diamond},
			{Type: currencyTypeBoundDiamond, Value: player.Currency.BoundDiamond},
			{Type: currencyTypeStamina, Value: player.Currency.Stamina},
		}
		writeBeanListHeader(w, beanCurrencyInfo, len(entries))
		for _, entry := range entries {
			writeCurrencyInfoBody(w, entry.Type, entry.Value, 0)
		}
		writeBeanListHeader(w, beanCurrencyBuyInfo, len(player.CurrencyBuys))
		for _, buy := range player.CurrencyBuys {
			writeCurrencyBuyInfoBody(w, buy)
		}
		for i := 0; i < 6; i++ {
			w.WriteLong(0)
		}
	})
}

func SoulLinkPanel(channels []state.SoulLinkChannelState) router.Packet {
	return buildPacket(2167, func(w *codec.Writer) {
		writeBeanListHeader(w, beanSoulLinkBean, len(channels))
		for _, channel := range channels {
			writeSoulLinkChannelBody(w, channel)
		}
	})
}

func XianNiInfo(x state.XianniState) router.Packet {
	return buildPacket(24903, func(w *codec.Writer) {
		w.WriteInt(0)
		w.WriteInt(0)
		writeBeanHeader(w, beanXianNiBean)
		writeXianNiBeanBody(w, x)
		w.WriteBool(false)
	})
}

func NoticeRecord() router.Packet {
	return buildPacket(30206, func(w *codec.Writer) {
		writeEmptyBeanList(w)
	})
}

func QWelfarePanel() router.Packet {
	return buildPacket(3219, func(w *codec.Writer) {
		writeEmptyBeanList(w)
	})
}

func ActivityAllSnapshot(serverTime int64) router.Packet {
	return buildPacket(3802, func(w *codec.Writer) {
		writeEmptyBeanList(w)
		writeEmptyBeanList(w)
		w.WriteLong(serverTime)
	})
}

func TimeLimitedActivityPanel() router.Packet {
	return buildPacket(5005, func(w *codec.Writer) {
		writeEmptyBeanList(w)
	})
}

func CardBattlePanel() router.Packet {
	return buildPacket(7866, func(w *codec.Writer) {
		w.WriteInt(0)
		w.WriteInt(0)
		writeEmptyIntListFromList(w)
		writeEmptyIntListFromList(w)
	})
}

func LevelSealInfo(levelSeal state.LevelSealState) router.Packet {
	return buildPacket(8502, func(w *codec.Writer) {
		w.WriteInt(levelSeal.PhysicalPower)
		w.WriteInt(levelSeal.Level)
	})
}

func BattleFinishIDs(ids []int32) router.Packet {
	return buildPacket(865, func(w *codec.Writer) {
		w.WriteIntList(ids)
	})
}

func BattleRewardList(ids []int32) router.Packet {
	return buildPacket(876, func(w *codec.Writer) {
		w.WriteIntList(ids)
	})
}

func TeamInfo() router.Packet {
	return buildPacket(6207, func(w *codec.Writer) {
		writeTeamVo(w)
		w.WriteBool(false)
	})
}

func CardBattleRoomPanel() router.Packet {
	return buildPacket(7810, func(w *codec.Writer) {
		w.WriteBool(false)
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteLong(0)
		w.WriteLong(0)
		writeCardBattleRoomSetVo(w, "", false, false, "")
		writeCardBattleWatchParamVo(w, 0, "", "", "")
		writeTypedEmptyBeanList(w, beanCardBattlePkPlayerVo)
		writeTypedEmptyBeanList(w, beanCardBattleWatchPositionVo)
	})
}

func ResourcesReward(rewardIDs []int32) router.Packet {
	return buildPacket(667, func(w *codec.Writer) {
		if len(rewardIDs) == 0 {
			writeEmptyIntListFromList(w)
			return
		}
		w.WriteIntList(rewardIDs)
	})
}

func MailInfo(mails []*state.Mail) router.Packet {
	return buildPacket(2702, func(w *codec.Writer) {
		writeBeanListHeader(w, beanMailBean, len(mails))
		for _, mail := range mails {
			writeMailBeanBody(w, mail)
		}
	})
}

func MailRead(mailID int64) router.Packet {
	return buildPacket(2706, func(w *codec.Writer) {
		w.WriteLong(mailID)
	})
}

func MailReward(mailIDs []int64) router.Packet {
	return buildPacket(2708, func(w *codec.Writer) {
		w.WriteTypedLongList(mailIDs)
	})
}

func MailRemove(mailIDs []int64) router.Packet {
	return buildPacket(2710, func(w *codec.Writer) {
		w.WriteTypedLongList(mailIDs)
	})
}

func ChatInfo(player *state.Player) router.Packet {
	return buildPacket(2518, func(w *codec.Writer) {
		writeBeanListHeader(w, beanPrivateChatPlayerBean, 0)
		writeChatPlayerBean(w, player)
	})
}

func ChatHistory(history []state.ChatMessage, player *state.Player) router.Packet {
	return buildPacket(2538, func(w *codec.Writer) {
		writeBeanListHeader(w, beanChatHistoryBean, len(history))
		for _, msg := range history {
			writeChatHistoryBody(w, resolveChatSender(player, msg), msg)
		}
	})
}

func Chat(player *state.Player, msg state.ChatMessage) router.Packet {
	return buildPacket(2502, func(w *codec.Writer) {
		writeResChatBody(w, player, nil, msg)
	})
}

func buildPacket(mid router.Mid, fn func(*codec.Writer)) router.Packet {
	writer := codec.NewWriter(256)
	fn(writer)
	return router.Packet{
		Mid:  mid,
		Body: writer.Bytes(),
	}
}

type clientDataEntry struct {
	Key   int32
	Value string
}

func resolveChatSender(current *state.Player, msg state.ChatMessage) *state.Player {
	if current == nil {
		return nil
	}
	if msg.SenderID == 0 || msg.SenderID == current.PlayerID {
		return current
	}

	sender := *current
	sender.PlayerID = msg.SenderID
	if msg.SenderName != "" {
		sender.Name = msg.SenderName
	}
	return &sender
}

func writeChatHistoryBody(w *codec.Writer, sender *state.Player, msg state.ChatMessage) {
	w.WriteInt(msg.ChatType)
	writeResChat(w, sender, nil, msg)
	writeResVoiceChat(w)
	w.WriteLong(msg.SentAt)
}

func writeResChat(w *codec.Writer, player *state.Player, target *state.Player, msg state.ChatMessage) {
	writeBeanHeader(w, 2502)
	writeResChatBody(w, player, target, msg)
}

func writeResChatBody(w *codec.Writer, player *state.Player, target *state.Player, msg state.ChatMessage) {
	w.WriteInt(msg.ChatType)
	writeChatPlayerBean(w, player)
	writeChatPlayerBean(w, target)
	writeChatBean(w, msg)
	writeEmptyBeanList(w)
	writeLineupReferenceBean(w, player)
}

func writeResVoiceChat(w *codec.Writer) {
	writeBeanHeader(w, 2504)
	writeResVoiceChatBody(w)
}

func writeSelectRoleVo(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanSelectRoleVo)
	writeSelectRoleVoBody(w, player)
}

func writeSelectRoleVoBody(w *codec.Writer, player *state.Player) {
	w.WriteLong(player.PlayerID)
	w.WriteString(player.Name)
	w.WriteInt(player.Job)
}

func writeClientDataList(w *codec.Writer, entries []clientDataEntry) {
	writeBeanListHeader(w, beanClientDataVo, len(entries))
	for _, entry := range entries {
		writeClientDataEntryBody(w, entry)
	}
}

func writeClientDataEntryBody(w *codec.Writer, entry clientDataEntry) {
	w.WriteInt(entry.Key)
	w.WriteString(entry.Value)
}

func writeNotificationVoBody(w *codec.Writer, setting state.NotificationSetting) {
	w.WriteInt(setting.ConfigID)
	w.WriteBool(setting.Open)
}

func writePointBody(w *codec.Writer, pos state.Position) {
	w.WriteInt(pos.X)
	w.WriteInt(pos.Y)
	w.WriteInt(pos.Z)
}

func writeItemUseNumBean(w *codec.Writer, modelID int32, num int64) {
	writeBeanHeader(w, beanItemUseNumBean)
	w.WriteInt(modelID)
	w.WriteLong(num)
}

func writeItemBeanStateBody(w *codec.Writer, item state.ItemState) {
	w.WriteLong(item.ID)
	w.WriteInt(item.Prototype)
	w.WriteInt(int32(item.Num))
	w.WriteBool(item.Bound)
	w.WriteLong(0)
	w.WriteLong(0)
	w.WriteBool(false)
	w.WriteInt(0)
	w.WriteIntList(nil)
	w.WriteInt(item.Prototype)
	w.WriteString("")
}

func writeMailBeanBody(w *codec.Writer, mail *state.Mail) {
	w.WriteLong(mail.ID)
	writeMailGlobalBean(w, mail.Title)
	writeMailGlobalBean(w, mail.Content)
	w.WriteByte(1)
	w.WriteBool(mail.Read)
	w.WriteBool(mail.Rewarded)
	w.WriteLong(mail.SendAt)
	w.WriteLong(mail.ExpireAt)
	writeItemMuseumBean(w, mail.ItemProtoID, mail.ItemCount)
	writeEmptyPlayerNameHeadBean(w)
	w.WriteInt(0)
	w.WriteString("")
	w.WriteBool(false)
}

func writeMailGlobalBean(w *codec.Writer, text string) {
	writeBeanHeader(w, beanMailGlobalBean)
	w.WriteInt(0)
	w.WriteStringList([]string{text})
	w.WriteIntList(nil)
}

func writePlayerMiniVo(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanPlayerMiniVo)
	writePlayerMiniVoBody(w, player)
}

func writePlayerBriefVo(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanPlayerBriefVo)
	writePlayerBriefVoBody(w, player)
}

func writeFunctionFirstOpenTimeBody(w *codec.Writer, openTime state.FunctionOpenTime) {
	w.WriteInt(openTime.FunctionID)
	w.WriteLong(openTime.FirstOpenTime)
}

func writeCardBattleRoomSetVo(w *codec.Writer, name string, amendmentMode bool, canWatch bool, password string) {
	writeBeanHeader(w, beanCardBattleRoomSetVo)
	w.WriteString(name)
	w.WriteBool(amendmentMode)
	w.WriteBool(canWatch)
	w.WriteString(password)
}

func writeCardBattleWatchParamVo(w *codec.Writer, battleID int64, battleVM string, watchVM string, battleVideoID string) {
	writeBeanHeader(w, beanCardBattleWatchParamVo)
	w.WriteLong(battleID)
	w.WriteString(battleVM)
	w.WriteString(watchVM)
	w.WriteString(battleVideoID)
}

func writeTeamVo(w *codec.Writer) {
	writeBeanHeader(w, beanTeamVo)
	w.WriteLong(0)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteBool(false)
	w.WriteLong(0)
	writeTypedEmptyBeanList(w, beanTeamMemberVo)
}

func writeGameSetInfoBody(w *codec.Writer, gs state.GameSetState) {
	w.WriteBool(gs.StaminaRecover)
	w.WriteBool(gs.ShopRefresh)
	w.WriteBool(gs.StaminaLargess)
	w.WriteBool(gs.SimpleModel)
	w.WriteBool(gs.BulletChat)
	w.WriteBool(gs.HostBulletChat)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeEmptyLongListFromList(w)
	writeEmptyBeanList(w)
	writeBattleSetEffectsBean(w)
	w.WriteBool(gs.Voice)
	w.WriteBool(gs.BattleEndRecoverLineup)
	w.WriteBool(gs.QuickLineup)
	w.WriteBool(gs.BattleEasy)
}

func writeBattleSetEffectsBean(w *codec.Writer) {
	writeBeanHeader(w, beanBattleSetEffectsBean)
	writeBattleSetEffectsBeanBody(w)
}

func writeBattleSetEffectsBeanBody(w *codec.Writer) {
	writeEmptyIntListFromList(w)
	w.WriteInt(0)
	writeEmptyIntListFromList(w)
	w.WriteInt(0)
	writeEmptyIntListFromList(w)
	writeEmptyIntListFromList(w)
}

func writeCardBeanBody(w *codec.Writer, card state.CardState) {
	w.WriteLong(card.ID)
	writeSoulLinkVoBody(w, card)
	w.WriteInt(card.Prototype)
	w.WriteInt(card.Level)
	w.WriteLong(card.LevelExp)
	w.WriteInt(card.Star)
	w.WriteInt(card.MiniStar)
	w.WriteInt(card.TitleLevel)
	w.WriteInt(card.Quality)
	w.WriteLong(card.FightPower)
	w.WriteInt(card.TalentPointMax)
	w.WriteInt(card.Appearance)
	w.WriteInt(primaryAppendPosition(card.MainAppendPos))
	writeBeanListHeader(w, beanAttributeVo, len(card.Attributes))
	for _, attr := range card.Attributes {
		writeAttributeVoBody(w, attr)
	}
	writeTypedEmptyBeanList(w, beanSoulRingBean)
	writeNullBean(w)
	writeNullBean(w)
	writeTypedEmptyBeanList(w, beanHiddenWeaponVo)
	w.WriteIntList(card.Skills)
	writeTypedEmptyBeanList(w, beanMasterBean)
	writeTypedEmptyBeanList(w, beanMasterBean)
	writeNullBean(w)
	writeTypedEmptyBeanList(w, beanSoulBoneVo)
	writeTypedEmptyBeanList(w, beanTalentPointVo)
	w.WriteInt(card.CardAdvancedStar)
	writeEmptyIntListFromList(w)
	writeEmptyIntListFromList(w)
	writeTypedEmptyBeanList(w, beanGodEquipmentBean)
	writeTypedEmptyBeanList(w, beanGodEquipmentBean)
	w.WriteLong(0)
	w.WriteInt(0)
	w.WriteIntList(card.MainAppendPos)
	w.WriteInt(card.EvolutionID)
	writeTypedEmptyBeanList(w, beanCardEvoSkillBean)
	writeEmptyIntListFromList(w)
	writeTypedEmptyBeanList(w, beanSoulGhostBean)
	writeTypedEmptyBeanList(w, beanSoulCoreVo)
	w.WriteBool(false)
	writeNullBean(w)
	w.WriteInt(0)
	w.WriteBool(card.EvoCoreActive)
	w.WriteInt(card.EvoCoreLevel)
	writeTypedEmptyBeanList(w, beanCardEvoCoreHoleBean)
	writeEmptyIntListFromList(w)
	writeTypedEmptyBeanList(w, beanMonsterOriginBean)
	w.WriteInt(0)
	writeNullBean(w)
	writeNullBean(w)
	writeNullBean(w)
	w.WriteInt(card.SPPHeadFrame)
	writeTypedEmptyBeanList(w, beanDeitiesRuleVo)
	writeEmptyIntListFromList(w)
}

func writeCardBriefVoBody(w *codec.Writer, card state.CardState) {
	w.WriteLong(card.ID)
	w.WriteInt(card.Prototype)
	w.WriteLong(card.FightPower)
	w.WriteInt(card.Level)
	w.WriteInt(card.Star)
	w.WriteInt(card.Quality)
	writeSoulLinkVoBody(w, card)
	w.WriteInt(card.Appearance)
	w.WriteInt(card.CardAdvancedStar)
	w.WriteInt(card.EvolutionID)
	w.WriteBool(card.EvoCoreActive)
	w.WriteInt(card.SPPHeadFrame)
}

func writeLineupVoBody(w *codec.Writer, player *state.Player, lineup state.LineupState) {
	w.WriteInt(lineup.LineupID)
	w.WriteInt(lineup.FormationType)
	w.WriteString(lineup.LineupName)
	w.WriteBool(lineup.SoulRingSet)
	w.WriteBool(lineup.SyncDefault)

	cardIDs := lineup.CardIDs
	writeBeanListHeader(w, beanCardLineupVo, len(cardIDs))
	for _, cardID := range cardIDs {
		if card, ok := findCardByID(player, cardID); ok {
			writeCardLineupVoBody(w, card)
		}
	}

	w.WriteLong(lineup.FightPower)
	w.WriteBool(lineup.Modify)
	w.WriteInt(lineup.DivineArtifactType)
	w.WriteIntList(lineup.ChooseSkillList)
	w.WriteBool(lineup.SoulBoneAndGodEquipSet)
	writeNullBean(w)
	writeEmptyBeanList(w)
	w.WriteBool(lineup.EmotionGodHasInit)
	w.WriteInt(lineup.DestinySystemHole)
	writeEmptyBeanList(w)
	writeNullBean(w)
}

func writeCardLineupVoBody(w *codec.Writer, card state.CardState) {
	w.WriteLong(card.ID)
	w.WriteLong(card.FightPower)
	w.WriteIntList(card.MainAppendPos)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeBeanListHeader(w, beanAttributeVo, len(card.Attributes))
	for _, attr := range card.Attributes {
		writeAttributeVoBody(w, attr)
	}
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteBool(false)
	writeNullBean(w)
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteBool(false)
	writeEmptyBeanList(w)
	writeEmptyBeanList(w)
	writeBeanListHeader(w, beanAttributeVo, len(card.Attributes))
	for _, attr := range card.Attributes {
		writeAttributeVoBody(w, attr)
	}
	w.WriteInt(0)
	w.WriteLong(0)
	writeEmptyBeanList(w)
	w.WriteBool(false)
}

func writeAttributeVoBody(w *codec.Writer, attr state.AttributeState) {
	w.WriteInt(attr.Type)
	w.WriteLong(attr.Value)
}

func writeCurrencyInfoBody(w *codec.Writer, currencyType int32, value int64, monthConsume int64) {
	w.WriteInt(currencyType)
	w.WriteLong(value)
	writeTypedEmptyBeanList(w, beanCurrencyTimeLimitInfo)
	w.WriteLong(monthConsume)
}

func writeCurrencyTimeLimitInfoBody(w *codec.Writer, overdueTime int64, value int64) {
	w.WriteLong(overdueTime)
	w.WriteLong(value)
}

func writeCurrencyBuyInfoBody(w *codec.Writer, buy state.CurrencyBuyState) {
	w.WriteInt(buy.BuyType)
	w.WriteInt(buy.Count)
}

func writeSoulLinkChannelBody(w *codec.Writer, channel state.SoulLinkChannelState) {
	w.WriteInt(channel.Position)
	w.WriteLong(channel.MainSoulLinkID)
	w.WriteInt(channel.UnlockNum)
	w.WriteInt(channel.CostUnlockNum)
	writeBeanListHeader(w, beanSoulLinkHoleBean, len(channel.Holes))
	for _, hole := range channel.Holes {
		writeSoulLinkHoleBody(w, hole)
	}
}

func writeSoulLinkHoleBody(w *codec.Writer, hole state.SoulLinkHoleState) {
	w.WriteInt(hole.Hole)
	w.WriteLong(hole.SoulLinkID)
	w.WriteLong(hole.LastOperateTime)
	w.WriteInt(hole.CDLevel)
}

func writeXianNiBeanBody(w *codec.Writer, x state.XianniState) {
	w.WriteLong(x.OpenTime)
	w.WriteLong(x.CloseTime)
	writeEmptyBeanList(w)
	w.WriteIntList(x.ProgressAwards)
}

func writePlayerMiniVoBody(w *codec.Writer, player *state.Player) {
	writePlayerNameHeadBean(w, player)
	if player == nil {
		w.WriteLong(0)
		w.WriteLong(0)
		w.WriteBool(false)
		return
	}
	w.WriteLong(player.FightPower)
	w.WriteLong(player.BraceFightPower)
	w.WriteBool(false)
}

func writePlayerBriefVoBody(w *codec.Writer, player *state.Player) {
	writePlayerMiniVo(w, player)
	if player == nil {
		w.WriteLong(0)
		w.WriteLong(0)
		w.WriteLong(0)
		return
	}
	w.WriteLong(player.CreatedAtMillis)
	w.WriteLong(0)
	w.WriteLong(0)
}

func writeChatPlayerBean(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanChatPlayerBean)
	writeChatPlayerBeanBody(w, player)
}

func writeChatPlayerBeanBody(w *codec.Writer, player *state.Player) {
	writePlayerNameHeadBean(w, player)
	if player == nil {
		w.WriteLong(0)
		w.WriteString("")
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteString("")
		w.WriteInt(0)
		w.WriteBool(false)
		w.WriteInt(0)
		writeWholePeopleTitleBriefBean(w)
		w.WriteBool(false)
		writeGrandTournamentTitleBriefBean(w)
		w.WriteInt(0)
		return
	}
	w.WriteLong(player.PlayerID)
	w.WriteString(player.Name)
	w.WriteInt(player.ActiveHeadFrame)
	w.WriteInt(player.Level)
	w.WriteInt(player.ServerID)
	w.WriteString(serverName(player.ServerID))
	w.WriteInt(0)
	w.WriteBool(false)
	w.WriteInt(0)
	writeWholePeopleTitleBriefBean(w)
	w.WriteBool(false)
	writeGrandTournamentTitleBriefBean(w)
	w.WriteInt(0)
}

func writeChatBean(w *codec.Writer, msg state.ChatMessage) {
	writeBeanHeader(w, beanChatBean)
	writeChatBeanBody(w, msg)
}

func writeChatBeanBody(w *codec.Writer, msg state.ChatMessage) {
	w.WriteInt(msg.NoticeID)
	w.WriteString(msg.ClientLink)
	w.WriteStringList(msg.Strings)
	w.WriteIntList(msg.Ints)
	w.WriteStringList(msg.Hides)
	writeEmptyItemMuseumBean(w)
	w.WriteString(msg.Param)
	writeTypedEmptyBeanList(w, beanPlayerNameBean)
	w.WriteInt(msg.FaceEmoji)
	w.WriteLong(msg.SentAt)
}

func writeResVoiceChatBody(w *codec.Writer) {
	w.WriteInt(0)
	w.WriteLong(0)
	writeEmptyChatPlayerBean(w)
	writeEmptyChatPlayerBean(w)
	w.WriteShort(0)
	w.WriteByte(0)
	w.WriteString("")
	w.WriteString("")
	w.WriteString("")
	w.WriteLong(0)
}

func writeLineupReferenceBean(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanLineupReferenceBean)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteString("")
	writePlayerNameHeadBean(w, player)
	w.WriteBool(false)
	writeBeanListHeader(w, beanCardBean, 0)
}

func writePlayerNameHeadBean(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanPlayerNameHeadBean)
	writePlayerNameHeadBeanBody(w, player)
}

func writePlayerNameHeadBeanBody(w *codec.Writer, player *state.Player) {
	writePlayerNameBean(w, player)
	if player == nil {
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteLong(0)
		w.WriteString("")
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteBool(false)
		w.WriteString("")
		w.WriteInt(0)
		w.WriteBool(false)
		writeWholePeopleTitleBriefBean(w)
		w.WriteInt(0)
		w.WriteInt(0)
		w.WriteString("")
		w.WriteInt(0)
		w.WriteBool(false)
		w.WriteInt(0)
		writeGrandTournamentTitleBriefBean(w)
		writeEmptyIntListFromList(w)
		w.WriteInt(0)
		return
	}
	w.WriteInt(player.Job)
	w.WriteInt(player.ActiveHeadFrame)
	w.WriteInt(0)
	w.WriteInt(player.Job)
	w.WriteInt(player.Level)
	w.WriteLong(0)
	w.WriteString("")
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteBool(true)
	w.WriteString(serverName(player.ServerID))
	w.WriteInt(0)
	w.WriteBool(false)
	writeWholePeopleTitleBriefBean(w)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteString(serverName(player.ServerID))
	w.WriteInt(0)
	w.WriteBool(false)
	w.WriteInt(1)
	writeGrandTournamentTitleBriefBean(w)
	writeEmptyIntListFromList(w)
	w.WriteInt(0)
}

func writePlayerNameBean(w *codec.Writer, player *state.Player) {
	writeBeanHeader(w, beanPlayerNameBean)
	writePlayerNameBeanBody(w, player)
}

func writePlayerNameBeanBody(w *codec.Writer, player *state.Player) {
	if player == nil {
		w.WriteInt(0)
		w.WriteLong(0)
		w.WriteString("")
		w.WriteInt(0)
		writeNilBeanList(w)
		w.WriteInt(0)
		writeNilBeanList(w)
		writeEmptyIntListFromList(w)
		writeNilBeanList(w)
		return
	}
	w.WriteInt(player.ServerID)
	w.WriteLong(player.PlayerID)
	w.WriteString(player.Name)
	w.WriteInt(player.Job)
	writeNilBeanList(w)
	w.WriteInt(0)
	writeNilBeanList(w)
	writeEmptyIntListFromList(w)
	writeNilBeanList(w)
}

func writeWholePeopleTitleBriefBean(w *codec.Writer) {
	writeBeanHeader(w, beanWholePeopleTitleBriefBean)
	w.WriteString("")
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(0)
}

func writeGrandTournamentTitleBriefBean(w *codec.Writer) {
	writeBeanHeader(w, beanGrandTournamentTitleBriefBean)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteBool(false)
	w.WriteBool(false)
	w.WriteLong(0)
	w.WriteNilStringList()
}

func writeItemMuseumBean(w *codec.Writer, prototype int32, num int32) {
	writeBeanHeader(w, beanItemMuseumBean)
	writeItemMuseumBeanBody(w, prototype, num)
}

func writeItemMuseumBeanBody(w *codec.Writer, prototype int32, num int32) {
	if prototype != 0 && num != 0 {
		writeBeanListHeader(w, beanItemIconBean, 1)
		writeItemIconBeanBody(w, prototype, num)
		writeBeanListHeader(w, beanItemBean, 1)
		writeItemBeanBody(w, prototype, num)
	} else {
		writeEmptyBeanList(w)
		writeEmptyBeanList(w)
	}
	for i := 0; i < 19; i++ {
		writeEmptyBeanList(w)
	}
}

func writeEmptyItemMuseumBean(w *codec.Writer) {
	writeBeanHeader(w, beanItemMuseumBean)
	writeEmptyItemMuseumBeanBody(w)
}

func writeEmptyItemMuseumBeanBody(w *codec.Writer) {
	for i := 0; i < 21; i++ {
		writeEmptyBeanList(w)
	}
}

func writeSoulLinkVoBody(w *codec.Writer, card state.CardState) {
	writeBeanHeader(w, beanSoulLinkVo)
	w.WriteLong(card.ID)
	w.WriteInt(card.Prototype)
	w.WriteInt(card.Quality)
	w.WriteInt(card.Appearance)
}

func writeItemIconBeanBody(w *codec.Writer, prototype int32, num int32) {
	w.WriteLong(0)
	w.WriteInt(prototype)
	w.WriteInt(num)
	w.WriteBool(false)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(0)
	w.WriteInt(prototype)
}

func writeItemBeanBody(w *codec.Writer, prototype int32, num int32) {
	w.WriteLong(0)
	w.WriteInt(prototype)
	w.WriteInt(num)
	w.WriteBool(false)
	w.WriteLong(0)
	w.WriteLong(0)
	w.WriteBool(false)
	w.WriteInt(0)
	w.WriteIntList(nil)
	w.WriteInt(prototype)
	w.WriteString("")
}

func writeEmptyChatPlayerBean(w *codec.Writer) {
	writeChatPlayerBean(w, nil)
}

func writeEmptyPlayerNameHeadBean(w *codec.Writer) {
	writePlayerNameHeadBean(w, nil)
}

func writeBeanHeader(w *codec.Writer, typeID int16) {
	w.WriteShort(typeID)
}

func writeNullBean(w *codec.Writer) {
	w.WriteShort(-1)
}

func writeNilBeanList(w *codec.Writer) {
	w.WriteShort(-1)
}

func writeEmptyBeanList(w *codec.Writer) {
	writeNilBeanList(w)
}

func writeTypedEmptyBeanList(w *codec.Writer, typeID int16) {
	writeBeanListHeader(w, typeID, 0)
}

func writeEmptyIntListFromList(w *codec.Writer) {
	w.WriteShort(-1)
}

func writeEmptyLongListFromList(w *codec.Writer) {
	w.WriteShort(-1)
}

func writeBeanListHeader(w *codec.Writer, typeID int16, count int) {
	if count == 0 {
		w.WriteShort(-22)
		w.WriteInt(0)
		return
	}
	w.WriteShort(-22)
	w.WriteInt(int32(count))
	w.WriteByte(1)
	w.WriteShort(typeID)
}

func serverName(serverID int32) string {
	if serverID == 0 {
		return "Local"
	}
	return "Local-" + strconv.Itoa(int(serverID))
}

func findCardByID(player *state.Player, cardID int64) (state.CardState, bool) {
	if player == nil {
		return state.CardState{}, false
	}
	for _, card := range player.Cards {
		if card.ID == cardID {
			return card, true
		}
	}
	return state.CardState{}, false
}

func defaultFormationCards(player *state.Player) []state.CardState {
	if player == nil {
		return nil
	}

	var cardIDs []int64
	for _, lineup := range player.Lineups {
		if lineup.SyncDefault {
			cardIDs = lineup.CardIDs
			break
		}
	}
	if len(cardIDs) == 0 && len(player.Lineups) > 0 {
		cardIDs = player.Lineups[0].CardIDs
	}
	if len(cardIDs) == 0 {
		return append([]state.CardState(nil), player.Cards...)
	}

	cards := make([]state.CardState, 0, len(cardIDs))
	for _, cardID := range cardIDs {
		if card, ok := findCardByID(player, cardID); ok {
			cards = append(cards, card)
		}
	}
	if len(cards) == 0 {
		return append([]state.CardState(nil), player.Cards...)
	}
	return cards
}

func primaryAppendPosition(positions []int32) int32 {
	if len(positions) == 0 {
		return 0
	}
	return positions[0]
}
