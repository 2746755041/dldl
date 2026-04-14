package persistence

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"dldlserver/internal/state"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

type notificationFeatureState struct {
	Settings []state.NotificationSetting `json:"settings"`
}

type functionFeatureState struct {
	Open           []int32                  `json:"open"`
	FirstOpenTimes []state.FunctionOpenTime `json:"firstOpenTimes"`
}

type currencyFeatureState struct {
	Buys []state.CurrencyBuyState `json:"buys"`
}

type soulLinkFeatureState struct {
	Channels []state.SoulLinkChannelState `json:"channels"`
}

type lineupFeatureState struct {
	Lineups []state.LineupState `json:"lineups"`
}

type inventoryExt struct {
	FightPower       int64                  `json:"fightPower"`
	LevelExp         int64                  `json:"levelExp"`
	MiniStar         int32                  `json:"miniStar"`
	TitleLevel       int32                  `json:"titleLevel"`
	TalentPointMax   int32                  `json:"talentPointMax"`
	Appearance       int32                  `json:"appearance"`
	CardAdvancedStar int32                  `json:"cardAdvancedStar"`
	EvolutionID      int32                  `json:"evolutionId"`
	EvoCoreActive    bool                   `json:"evoCoreActive"`
	EvoCoreLevel     int32                  `json:"evoCoreLevel"`
	SPPHeadFrame     int32                  `json:"sppHeadFrame"`
	MainAppendPos    []int32                `json:"mainAppendPos"`
	Skills           []int32                `json:"skills"`
	Attributes       []state.AttributeState `json:"attributes"`
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if dbPath == "" {
		dbPath = filepath.Join("run", "localstack.db")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	store := &SQLiteStore{db: db}
	if err := store.init(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteStore) MaxIDs() (int64, int64, error) {
	var playerID int64
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM role`).Scan(&playerID); err != nil {
		return 0, 0, fmt.Errorf("query max role id: %w", err)
	}

	var mailID int64
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM mail_box`).Scan(&mailID); err != nil {
		return 0, 0, fmt.Errorf("query max mail id: %w", err)
	}
	return playerID, mailID, nil
}

func (s *SQLiteStore) LoadPlayer(account string) (*state.Player, error) {
	row := s.db.QueryRow(`
SELECT
  id, zone_id, account, name, job, level, fight_power, brace_fight_power, exp,
  change_name_count, follow_effect, pet_show, role_active_id, active_head_frame,
  gm_god_type, created_at_ms, last_relogin_token
FROM role
WHERE account = ?`, account)

	player := &state.Player{}
	var createdAt int64
	if err := row.Scan(
		&player.PlayerID,
		&player.ServerID,
		&player.Account,
		&player.Name,
		&player.Job,
		&player.Level,
		&player.FightPower,
		&player.BraceFightPower,
		&player.Exp,
		&player.ChangeNameCount,
		&player.FollowEffect,
		&player.PetShow,
		&player.RoleActiveID,
		&player.ActiveHeadFrame,
		&player.GMGodType,
		&createdAt,
		&player.LastReloginToken,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("load role: %w", err)
	}
	player.CreatedAtMillis = createdAt

	var clientDataJSON string
	if err := s.db.QueryRow(`SELECT COALESCE(client_data_json, '{}') FROM role_profile WHERE role_id = ?`, player.PlayerID).Scan(&clientDataJSON); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("load role profile: %w", err)
	}
	player.ClientData = map[int32]string{}
	if clientDataJSON != "" {
		if err := json.Unmarshal([]byte(clientDataJSON), &player.ClientData); err != nil {
			return nil, fmt.Errorf("decode client data: %w", err)
		}
	}

	if err := s.loadScene(player); err != nil {
		return nil, err
	}
	if err := s.loadCurrency(player); err != nil {
		return nil, err
	}
	if err := s.loadInventory(player); err != nil {
		return nil, err
	}
	if err := s.loadFeatureStates(player); err != nil {
		return nil, err
	}
	mails, err := s.loadMails(player.PlayerID)
	if err != nil {
		return nil, err
	}
	player.Mails = mails
	s.normalizePlayer(player)
	return player, nil
}

func (s *SQLiteStore) SavePlayer(player *state.Player) error {
	if player == nil {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin save player tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	now := time.Now().UnixMilli()
	if _, err = tx.Exec(`
INSERT INTO account (account, server_id, role_id, created_at_ms, updated_at_ms)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(account) DO UPDATE SET
  server_id = excluded.server_id,
  role_id = excluded.role_id,
  updated_at_ms = excluded.updated_at_ms`,
		player.Account, player.ServerID, player.PlayerID, now, now); err != nil {
		return fmt.Errorf("upsert account: %w", err)
	}

	if _, err = tx.Exec(`
INSERT INTO role (
  id, zone_id, account, name, job, level, fight_power, brace_fight_power, exp,
  change_name_count, follow_effect, pet_show, role_active_id, active_head_frame,
  gm_god_type, created_at_ms, last_relogin_token
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  zone_id = excluded.zone_id,
  account = excluded.account,
  name = excluded.name,
  job = excluded.job,
  level = excluded.level,
  fight_power = excluded.fight_power,
  brace_fight_power = excluded.brace_fight_power,
  exp = excluded.exp,
  change_name_count = excluded.change_name_count,
  follow_effect = excluded.follow_effect,
  pet_show = excluded.pet_show,
  role_active_id = excluded.role_active_id,
  active_head_frame = excluded.active_head_frame,
  gm_god_type = excluded.gm_god_type,
  last_relogin_token = excluded.last_relogin_token`,
		player.PlayerID, player.ServerID, player.Account, player.Name, player.Job, player.Level,
		player.FightPower, player.BraceFightPower, player.Exp, player.ChangeNameCount, player.FollowEffect,
		player.PetShow, player.RoleActiveID, player.ActiveHeadFrame, player.GMGodType,
		player.CreatedAtMillis, player.LastReloginToken); err != nil {
		return fmt.Errorf("upsert role: %w", err)
	}

	clientDataJSON, err := json.Marshal(player.ClientData)
	if err != nil {
		return fmt.Errorf("encode client data: %w", err)
	}
	if _, err = tx.Exec(`
INSERT INTO role_profile (role_id, client_data_json)
VALUES (?, ?)
ON CONFLICT(role_id) DO UPDATE SET client_data_json = excluded.client_data_json`,
		player.PlayerID, string(clientDataJSON)); err != nil {
		return fmt.Errorf("upsert role profile: %w", err)
	}

	if _, err = tx.Exec(`
INSERT INTO role_scene_state (
  role_id, map_id, line_id, pos_x, pos_y, pos_z, dir_x, dir_y, dir_z
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(role_id) DO UPDATE SET
  map_id = excluded.map_id,
  line_id = excluded.line_id,
  pos_x = excluded.pos_x,
  pos_y = excluded.pos_y,
  pos_z = excluded.pos_z,
  dir_x = excluded.dir_x,
  dir_y = excluded.dir_y,
  dir_z = excluded.dir_z`,
		player.PlayerID, player.SceneMapID, player.SceneLineID, player.ScenePosition.X, player.ScenePosition.Y,
		player.ScenePosition.Z, player.SceneDirection.X, player.SceneDirection.Y, player.SceneDirection.Z); err != nil {
		return fmt.Errorf("upsert scene state: %w", err)
	}

	if _, err = tx.Exec(`
INSERT INTO role_currency (role_id, gold, diamond, bound_diamond, stamina)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(role_id) DO UPDATE SET
  gold = excluded.gold,
  diamond = excluded.diamond,
  bound_diamond = excluded.bound_diamond,
  stamina = excluded.stamina`,
		player.PlayerID, player.Currency.Gold, player.Currency.Diamond, player.Currency.BoundDiamond, player.Currency.Stamina); err != nil {
		return fmt.Errorf("upsert role currency: %w", err)
	}

	if err = s.replaceInventory(tx, player); err != nil {
		return err
	}

	if err = s.saveFeatureStates(tx, player); err != nil {
		return err
	}
	if err = s.replaceMails(tx, player.PlayerID, player.Mails); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit save player tx: %w", err)
	}
	return nil
}

func (s *SQLiteStore) LoadChatHistory(limit int) ([]state.ChatMessage, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`
SELECT sender_id, sender_name, chat_type, target_id, notice_id, client_link, strings_json, hides_json, ints_json, param, face_emoji, sent_at_ms
FROM chat_message
ORDER BY sent_at_ms DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("query chat history: %w", err)
	}
	defer rows.Close()

	history := make([]state.ChatMessage, 0, limit)
	for rows.Next() {
		var msg state.ChatMessage
		var stringsJSON, hidesJSON, intsJSON string
		if err := rows.Scan(&msg.SenderID, &msg.SenderName, &msg.ChatType, &msg.TargetID, &msg.NoticeID,
			&msg.ClientLink, &stringsJSON, &hidesJSON, &intsJSON, &msg.Param, &msg.FaceEmoji, &msg.SentAt); err != nil {
			return nil, fmt.Errorf("scan chat history: %w", err)
		}
		if err := json.Unmarshal([]byte(stringsJSON), &msg.Strings); err != nil {
			return nil, fmt.Errorf("decode chat strings: %w", err)
		}
		if err := json.Unmarshal([]byte(hidesJSON), &msg.Hides); err != nil {
			return nil, fmt.Errorf("decode chat hides: %w", err)
		}
		if err := json.Unmarshal([]byte(intsJSON), &msg.Ints); err != nil {
			return nil, fmt.Errorf("decode chat ints: %w", err)
		}
		history = append(history, msg)
	}
	for left, right := 0, len(history)-1; left < right; left, right = left+1, right-1 {
		history[left], history[right] = history[right], history[left]
	}
	return history, rows.Err()
}

func (s *SQLiteStore) AppendChat(msg state.ChatMessage) error {
	stringsJSON, err := json.Marshal(msg.Strings)
	if err != nil {
		return fmt.Errorf("encode chat strings: %w", err)
	}
	hidesJSON, err := json.Marshal(msg.Hides)
	if err != nil {
		return fmt.Errorf("encode chat hides: %w", err)
	}
	intsJSON, err := json.Marshal(msg.Ints)
	if err != nil {
		return fmt.Errorf("encode chat ints: %w", err)
	}

	if _, err := s.db.Exec(`
INSERT INTO chat_message (
  sender_id, sender_name, chat_type, target_id, notice_id, client_link,
  strings_json, hides_json, ints_json, param, face_emoji, sent_at_ms
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		msg.SenderID, msg.SenderName, msg.ChatType, msg.TargetID, msg.NoticeID, msg.ClientLink,
		string(stringsJSON), string(hidesJSON), string(intsJSON), msg.Param, msg.FaceEmoji, msg.SentAt); err != nil {
		return fmt.Errorf("insert chat message: %w", err)
	}
	return nil
}

func (s *SQLiteStore) init() error {
	if _, err := s.db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		return fmt.Errorf("set journal mode: %w", err)
	}
	if _, err := s.db.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		return fmt.Errorf("enable foreign keys: %w", err)
	}
	if _, err := s.db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("init sqlite schema: %w", err)
	}
	return nil
}

func (s *SQLiteStore) loadScene(player *state.Player) error {
	row := s.db.QueryRow(`
SELECT map_id, line_id, pos_x, pos_y, pos_z, dir_x, dir_y, dir_z
FROM role_scene_state
WHERE role_id = ?`, player.PlayerID)
	err := row.Scan(&player.SceneMapID, &player.SceneLineID, &player.ScenePosition.X, &player.ScenePosition.Y,
		&player.ScenePosition.Z, &player.SceneDirection.X, &player.SceneDirection.Y, &player.SceneDirection.Z)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load scene state: %w", err)
	}
	return nil
}

func (s *SQLiteStore) loadCurrency(player *state.Player) error {
	row := s.db.QueryRow(`
SELECT gold, diamond, bound_diamond, stamina
FROM role_currency
WHERE role_id = ?`, player.PlayerID)
	err := row.Scan(&player.Currency.Gold, &player.Currency.Diamond, &player.Currency.BoundDiamond, &player.Currency.Stamina)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load role currency: %w", err)
	}
	return nil
}

func (s *SQLiteStore) loadFeatureStates(player *state.Player) error {
	rows, err := s.db.Query(`
SELECT feature_code, state_json
FROM role_feature_state
WHERE role_id = ?`, player.PlayerID)
	if err != nil {
		return fmt.Errorf("query feature states: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var featureCode string
		var stateJSON string
		if err := rows.Scan(&featureCode, &stateJSON); err != nil {
			return fmt.Errorf("scan feature state: %w", err)
		}
		if err := decodeFeatureState(player, featureCode, stateJSON); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *SQLiteStore) loadInventory(player *state.Player) error {
	rows, err := s.db.Query(`
SELECT id, museum_type, prototype_id, item_num, bound, level, star, position, ext_json
FROM inventory_item
WHERE role_id = ?
ORDER BY museum_type, position, id`, player.PlayerID)
	if err != nil {
		return fmt.Errorf("query inventory items: %w", err)
	}
	defer rows.Close()

	player.Items = []state.ItemState{}
	player.Cards = []state.CardState{}
	for rows.Next() {
		var (
			id         int64
			museumType string
			prototype  int32
			itemNum    int64
			bound      int
			level      int32
			star       int32
			position   int32
			extJSON    string
		)
		if err := rows.Scan(&id, &museumType, &prototype, &itemNum, &bound, &level, &star, &position, &extJSON); err != nil {
			return fmt.Errorf("scan inventory item: %w", err)
		}

		switch museumType {
		case "card":
			card := state.CardState{
				ID:        id,
				Prototype: prototype,
				Level:     level,
				Star:      star,
			}
			if extJSON != "" {
				ext := inventoryExt{}
				if err := json.Unmarshal([]byte(extJSON), &ext); err != nil {
					return fmt.Errorf("decode card inventory ext: %w", err)
				}
				card.LevelExp = ext.LevelExp
				card.FightPower = ext.FightPower
				card.MiniStar = ext.MiniStar
				card.TitleLevel = ext.TitleLevel
				card.TalentPointMax = ext.TalentPointMax
				card.Appearance = ext.Appearance
				card.CardAdvancedStar = ext.CardAdvancedStar
				card.EvolutionID = ext.EvolutionID
				card.EvoCoreActive = ext.EvoCoreActive
				card.EvoCoreLevel = ext.EvoCoreLevel
				card.SPPHeadFrame = ext.SPPHeadFrame
				card.MainAppendPos = ext.MainAppendPos
				card.Skills = ext.Skills
				card.Attributes = ext.Attributes
			}
			player.Cards = append(player.Cards, card)
		default:
			player.Items = append(player.Items, state.ItemState{
				ID:        id,
				Prototype: prototype,
				Num:       itemNum,
				Bound:     bound != 0,
				Level:     level,
				Star:      star,
				Position:  position,
				Kind:      museumType,
			})
		}
	}
	return rows.Err()
}

func (s *SQLiteStore) loadMails(playerID int64) ([]*state.Mail, error) {
	rows, err := s.db.Query(`
SELECT id, title, content, read_state, reward_state, item_proto_id, item_count, send_at_ms, expire_at_ms
FROM mail_box
WHERE role_id = ? AND delete_state = 0
ORDER BY send_at_ms DESC, id DESC`, playerID)
	if err != nil {
		return nil, fmt.Errorf("query mails: %w", err)
	}
	defer rows.Close()

	mails := make([]*state.Mail, 0, 8)
	for rows.Next() {
		mail := &state.Mail{}
		var readState, rewardState int
		if err := rows.Scan(&mail.ID, &mail.Title, &mail.Content, &readState, &rewardState, &mail.ItemProtoID,
			&mail.ItemCount, &mail.SendAt, &mail.ExpireAt); err != nil {
			return nil, fmt.Errorf("scan mail: %w", err)
		}
		mail.Read = readState != 0
		mail.Rewarded = rewardState != 0
		mails = append(mails, mail)
	}
	return mails, rows.Err()
}

func (s *SQLiteStore) replaceInventory(tx *sql.Tx, player *state.Player) error {
	if _, err := tx.Exec(`DELETE FROM inventory_item WHERE role_id = ?`, player.PlayerID); err != nil {
		return fmt.Errorf("delete inventory items: %w", err)
	}

	for _, item := range player.Items {
		bound := 0
		if item.Bound {
			bound = 1
		}
		if _, err := tx.Exec(`
INSERT INTO inventory_item (
  id, role_id, museum_type, prototype_id, item_num, bound, level, star, position, ext_json
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			item.ID, player.PlayerID, item.Kind, item.Prototype, item.Num, bound, item.Level, item.Star, item.Position, "{}"); err != nil {
			return fmt.Errorf("insert inventory item: %w", err)
		}
	}

	for idx, card := range player.Cards {
		extRaw, err := json.Marshal(inventoryExt{
			FightPower:       card.FightPower,
			LevelExp:         card.LevelExp,
			MiniStar:         card.MiniStar,
			TitleLevel:       card.TitleLevel,
			TalentPointMax:   card.TalentPointMax,
			Appearance:       card.Appearance,
			CardAdvancedStar: card.CardAdvancedStar,
			EvolutionID:      card.EvolutionID,
			EvoCoreActive:    card.EvoCoreActive,
			EvoCoreLevel:     card.EvoCoreLevel,
			SPPHeadFrame:     card.SPPHeadFrame,
			MainAppendPos:    card.MainAppendPos,
			Skills:           card.Skills,
			Attributes:       card.Attributes,
		})
		if err != nil {
			return fmt.Errorf("encode card inventory ext: %w", err)
		}
		if _, err := tx.Exec(`
INSERT INTO inventory_item (
  id, role_id, museum_type, prototype_id, item_num, bound, level, star, position, ext_json
) VALUES (?, ?, 'card', ?, 1, 1, ?, ?, ?, ?)`,
			card.ID, player.PlayerID, card.Prototype, card.Level, card.Quality, idx+1, string(extRaw)); err != nil {
			return fmt.Errorf("insert card inventory: %w", err)
		}
	}
	return nil
}

func (s *SQLiteStore) replaceMails(tx *sql.Tx, playerID int64, mails []*state.Mail) error {
	if _, err := tx.Exec(`DELETE FROM mail_box WHERE role_id = ?`, playerID); err != nil {
		return fmt.Errorf("delete mails: %w", err)
	}
	for _, mail := range mails {
		readState := 0
		if mail.Read {
			readState = 1
		}
		rewardState := 0
		if mail.Rewarded {
			rewardState = 1
		}
		if _, err := tx.Exec(`
INSERT INTO mail_box (
  id, role_id, title, content, read_state, reward_state, item_proto_id, item_count, send_at_ms, expire_at_ms, delete_state
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
			mail.ID, playerID, mail.Title, mail.Content, readState, rewardState, mail.ItemProtoID, mail.ItemCount, mail.SendAt, mail.ExpireAt); err != nil {
			return fmt.Errorf("insert mail: %w", err)
		}
	}
	return nil
}

func (s *SQLiteStore) saveFeatureStates(tx *sql.Tx, player *state.Player) error {
	featureStates := map[string]any{
		"notification": notificationFeatureState{Settings: player.Notification},
		"function": functionFeatureState{
			Open:           player.FunctionOpenIDs,
			FirstOpenTimes: player.FunctionOpenTime,
		},
		"game_set":     player.GameSet,
		"currency_ext": currencyFeatureState{Buys: player.CurrencyBuys},
		"level_seal":   player.LevelSeal,
		"lineup":       lineupFeatureState{Lineups: player.Lineups},
		"soul_link":    soulLinkFeatureState{Channels: player.SoulLinks},
		"xianni":       player.Xianni,
	}
	for featureCode, payload := range featureStates {
		raw, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode feature state %s: %w", featureCode, err)
		}
		if _, err := tx.Exec(`
INSERT INTO role_feature_state (role_id, feature_code, state_json)
VALUES (?, ?, ?)
ON CONFLICT(role_id, feature_code) DO UPDATE SET
  state_json = excluded.state_json`,
			player.PlayerID, featureCode, string(raw)); err != nil {
			return fmt.Errorf("upsert feature state %s: %w", featureCode, err)
		}
	}
	return nil
}

func decodeFeatureState(player *state.Player, featureCode string, stateJSON string) error {
	switch featureCode {
	case "notification":
		payload := notificationFeatureState{}
		if err := json.Unmarshal([]byte(stateJSON), &payload); err != nil {
			return fmt.Errorf("decode notification feature: %w", err)
		}
		player.Notification = payload.Settings
	case "function":
		payload := functionFeatureState{}
		if err := json.Unmarshal([]byte(stateJSON), &payload); err != nil {
			return fmt.Errorf("decode function feature: %w", err)
		}
		player.FunctionOpenIDs = payload.Open
		player.FunctionOpenTime = payload.FirstOpenTimes
	case "game_set":
		if err := json.Unmarshal([]byte(stateJSON), &player.GameSet); err != nil {
			return fmt.Errorf("decode game_set feature: %w", err)
		}
	case "currency_ext":
		payload := currencyFeatureState{}
		if err := json.Unmarshal([]byte(stateJSON), &payload); err != nil {
			return fmt.Errorf("decode currency_ext feature: %w", err)
		}
		player.CurrencyBuys = payload.Buys
	case "level_seal":
		if err := json.Unmarshal([]byte(stateJSON), &player.LevelSeal); err != nil {
			return fmt.Errorf("decode level_seal feature: %w", err)
		}
	case "lineup":
		payload := lineupFeatureState{}
		if err := json.Unmarshal([]byte(stateJSON), &payload); err != nil {
			return fmt.Errorf("decode lineup feature: %w", err)
		}
		player.Lineups = payload.Lineups
	case "soul_link":
		payload := soulLinkFeatureState{}
		if err := json.Unmarshal([]byte(stateJSON), &payload); err != nil {
			return fmt.Errorf("decode soul_link feature: %w", err)
		}
		player.SoulLinks = payload.Channels
	case "xianni":
		if err := json.Unmarshal([]byte(stateJSON), &player.Xianni); err != nil {
			return fmt.Errorf("decode xianni feature: %w", err)
		}
	}
	return nil
}

func (s *SQLiteStore) normalizePlayer(player *state.Player) {
	if player == nil {
		return
	}
	if player.ClientData == nil {
		player.ClientData = make(map[int32]string)
	}
	if player.Notification == nil {
		player.Notification = []state.NotificationSetting{}
	}
	if player.FunctionOpenIDs == nil {
		player.FunctionOpenIDs = []int32{}
	}
	if player.FunctionOpenTime == nil {
		player.FunctionOpenTime = []state.FunctionOpenTime{}
	}
	if player.CurrencyBuys == nil {
		player.CurrencyBuys = []state.CurrencyBuyState{}
	}
	if player.Items == nil {
		player.Items = []state.ItemState{}
	}
	if player.Cards == nil {
		player.Cards = []state.CardState{}
	}
	for i := range player.Cards {
		if player.Cards[i].MainAppendPos == nil {
			player.Cards[i].MainAppendPos = []int32{}
		}
		if player.Cards[i].Skills == nil {
			player.Cards[i].Skills = []int32{}
		}
		if player.Cards[i].Attributes == nil {
			player.Cards[i].Attributes = []state.AttributeState{}
		}
	}
	if player.SoulLinks == nil {
		player.SoulLinks = []state.SoulLinkChannelState{}
	}
	for i := range player.SoulLinks {
		if player.SoulLinks[i].Holes == nil {
			player.SoulLinks[i].Holes = []state.SoulLinkHoleState{}
		}
	}
	if player.Lineups == nil {
		player.Lineups = []state.LineupState{}
	}
	for i := range player.Lineups {
		if player.Lineups[i].CardIDs == nil {
			player.Lineups[i].CardIDs = []int64{}
		}
		if player.Lineups[i].ChooseSkillList == nil {
			player.Lineups[i].ChooseSkillList = []int32{}
		}
	}
	if player.Xianni.ProgressAwards == nil {
		player.Xianni.ProgressAwards = []int32{}
	}
	if player.Mails == nil {
		player.Mails = []*state.Mail{}
	}
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS account (
  account TEXT PRIMARY KEY,
  server_id INTEGER NOT NULL,
  role_id INTEGER NOT NULL,
  created_at_ms INTEGER NOT NULL,
  updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS role (
  id INTEGER PRIMARY KEY,
  zone_id INTEGER NOT NULL,
  account TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  job INTEGER NOT NULL,
  level INTEGER NOT NULL,
  fight_power INTEGER NOT NULL,
  brace_fight_power INTEGER NOT NULL,
  exp INTEGER NOT NULL,
  change_name_count INTEGER NOT NULL,
  follow_effect INTEGER NOT NULL,
  pet_show INTEGER NOT NULL,
  role_active_id INTEGER NOT NULL,
  active_head_frame INTEGER NOT NULL,
  gm_god_type INTEGER NOT NULL,
  created_at_ms INTEGER NOT NULL,
  last_relogin_token TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS role_profile (
  role_id INTEGER PRIMARY KEY,
  client_data_json TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS role_scene_state (
  role_id INTEGER PRIMARY KEY,
  map_id INTEGER NOT NULL,
  line_id INTEGER NOT NULL,
  pos_x INTEGER NOT NULL,
  pos_y INTEGER NOT NULL,
  pos_z INTEGER NOT NULL,
  dir_x INTEGER NOT NULL,
  dir_y INTEGER NOT NULL,
  dir_z INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS role_currency (
  role_id INTEGER PRIMARY KEY,
  gold INTEGER NOT NULL DEFAULT 0,
  diamond INTEGER NOT NULL DEFAULT 0,
  bound_diamond INTEGER NOT NULL DEFAULT 0,
  stamina INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS role_feature_state (
  role_id INTEGER NOT NULL,
  feature_code TEXT NOT NULL,
  state_json TEXT NOT NULL,
  PRIMARY KEY (role_id, feature_code)
);

CREATE TABLE IF NOT EXISTS inventory_item (
  id INTEGER PRIMARY KEY,
  role_id INTEGER NOT NULL,
  museum_type TEXT NOT NULL,
  prototype_id INTEGER NOT NULL,
  item_num INTEGER NOT NULL DEFAULT 1,
  bound INTEGER NOT NULL DEFAULT 0,
  level INTEGER NOT NULL DEFAULT 0,
  star INTEGER NOT NULL DEFAULT 0,
  position INTEGER NOT NULL DEFAULT 0,
  ext_json TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS mail_box (
  id INTEGER PRIMARY KEY,
  role_id INTEGER NOT NULL,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  read_state INTEGER NOT NULL DEFAULT 0,
  reward_state INTEGER NOT NULL DEFAULT 0,
  item_proto_id INTEGER NOT NULL DEFAULT 0,
  item_count INTEGER NOT NULL DEFAULT 0,
  send_at_ms INTEGER NOT NULL,
  expire_at_ms INTEGER NOT NULL,
  delete_state INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS chat_message (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  sender_id INTEGER NOT NULL,
  sender_name TEXT NOT NULL,
  chat_type INTEGER NOT NULL,
  target_id INTEGER NOT NULL,
  notice_id INTEGER NOT NULL DEFAULT 0,
  client_link TEXT NOT NULL DEFAULT '',
  strings_json TEXT NOT NULL DEFAULT '[]',
  hides_json TEXT NOT NULL DEFAULT '[]',
  ints_json TEXT NOT NULL DEFAULT '[]',
  param TEXT NOT NULL DEFAULT '',
  face_emoji INTEGER NOT NULL DEFAULT 0,
  sent_at_ms INTEGER NOT NULL
);
`
