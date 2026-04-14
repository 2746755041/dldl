package router

import "context"

type Mid int32

type Module string

const (
	ModuleUser   Module = "user"
	ModulePlayer Module = "player"
	ModuleMap    Module = "map"
	ModuleBattle Module = "battle"
	ModuleGuild  Module = "guild"
	ModuleGChat  Module = "gchat"
	ModuleMail   Module = "mail"
	ModuleTeam   Module = "team"
)

type Service string

const (
	ServiceGateway Service = "gateway"
	ServicePlayer  Service = "player-service"
	ServiceScene   Service = "scene-service"
	ServiceBattle  Service = "battle-service"
	ServiceSocial  Service = "social-service"
	ServiceRank    Service = "rank-service"
	ServiceAct     Service = "activity-service"
	ServiceCross   Service = "cross-service"
)

type Session struct {
	SessionID       string
	Account         string
	AccountID       uint64
	RoleID          uint64
	ZoneID          int32
	ProtocolVersion string
	ClientVersion   string
	MessageVersion  string
	SceneNodeID     string
	BattleNodeID    string
}

type Packet struct {
	Mid  Mid
	Body []byte
}

type DispatchResult struct {
	TargetService Service
	TargetNodeID  string
	Packets       []Packet
}

type ServiceHandler interface {
	Handle(*Context, Route) (*DispatchResult, error)
}

type Services struct {
	Player ServiceHandler
	Scene  ServiceHandler
	Battle ServiceHandler
	Social ServiceHandler
}

type Context struct {
	context.Context
	Session  *Session
	Packet   Packet
	Route    Route
	Services *Services
}

type HandlerFunc func(*Context) (*DispatchResult, error)
