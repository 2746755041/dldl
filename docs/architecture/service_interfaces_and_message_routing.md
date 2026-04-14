# 各服务接口与消息路由设计

## 1. 设计目标

这份设计把现有客户端协议直接映射为：

1. 外部 HTTP 接口
2. 外部 Socket 消息接入
3. Gateway 分发规则
4. 内部服务 RPC 接口
5. 服务到客户端的反向推送规则

目标不是把所有协议一次性写完，而是先形成能支撑首批开发的“路由与接口骨架”。

## 2. 服务拆分

建议的服务清单如下：

- `login-api`
- `gateway`
- `session-router`
- `player-service`
- `scene-service`
- `battle-service`
- `social-service`
- `activity-service`
- `rank-service`
- `cross-service`
- `gm-ops`

职责划分：

- `login-api`
  - 平台登录、服务器列表、公告、扫码登录、登录票据签发
- `gateway`
  - 长连接、编解码、限流、心跳、路由、推送
- `session-router`
  - 角色会话绑定、目标服务定位、断线重连恢复
- `player-service`
  - 账号进入游戏、角色创建、玩家主状态、背包与货币、基础通知
- `scene-service`
  - 地图进入、切图、移动、AOI、怪物与场景对象
- `battle-service`
  - 开战、入战、战斗演算、结算、战报、重连
- `social-service`
  - 公会、聊天、邮件、队伍
- `activity-service`
  - 活动状态、活动领奖、活动任务、活动榜
- `rank-service`
  - 区服榜、活动榜、跨服榜
- `cross-service`
  - 跨服房间、跨服赛季、跨服结算
- `gm-ops`
  - GM、审计、补偿、封禁、运营开关

## 3. HTTP 接口设计

## 3.1 对应客户端已有 HTTP 路径

根据当前客户端与 dump，建议优先兼容以下接口：

| 功能 | Method | Path |
|---|---|---|
| 导量/引导信息 | `GET` | `/client/login/guide` |
| 服务器列表 | `GET` | `/client/main/servers` |
| 推荐服列表 | `GET` | `/client/main/recommend` |
| 已有角色服务器列表 | `GET` | `/client/main/roles` |
| 大区列表 | `GET` | `/client/main/zones` |
| Web 登录校验 | `GET` | `/client/login/check` |
| 公告 | `GET` | `/client/notice` |
| PC 扫码绑定 | `POST` | `/api/client/dlapp/37wan/qr/bindQrcode` |

## 3.2 login-api 内部接口建议

### AuthService

```proto
service AuthService {
  rpc VerifyPlatformLogin(VerifyPlatformLoginReq) returns (VerifyPlatformLoginRes);
  rpc CreateLoginTicket(CreateLoginTicketReq) returns (CreateLoginTicketRes);
  rpc VerifyReconnectToken(VerifyReconnectTokenReq) returns (VerifyReconnectTokenRes);
  rpc RefreshReconnectToken(RefreshReconnectTokenReq) returns (RefreshReconnectTokenRes);
}
```

### ServerListService

```proto
service ServerListService {
  rpc QueryServerList(QueryServerListReq) returns (QueryServerListRes);
  rpc QueryRecommendServers(QueryRecommendServersReq) returns (QueryRecommendServersRes);
  rpc QueryRoleServers(QueryRoleServersReq) returns (QueryRoleServersRes);
  rpc QueryZones(QueryZonesReq) returns (QueryZonesRes);
}
```

### NoticeService

```proto
service NoticeService {
  rpc QueryNotice(QueryNoticeReq) returns (QueryNoticeRes);
}
```

## 4. Socket 总体链路

客户端长连接建议流程：

1. 客户端连接 `gateway`
2. 发送 `104 ReqUpdateProtocol`
3. 网关或协议服务返回 `108 ResUpdateProtocol`
4. 客户端发送 `114 ReqPlatformLogin` 或 `101 ReqAccountLogin`
5. `gateway` 调 `player-service` 完成登录
6. 返回 `105 ResAccountLogin`
7. 客户端发送 `637 ReqClientLoginSuccess`
8. `player-service` 推基础态，必要时通知 `scene-service` 入图
9. 后续业务包按 `mid -> module -> target service` 分发

## 5. Gateway 设计

## 5.1 连接阶段职责

`gateway` 需要完成：

- 连接建立与断开
- 包头解析
- `mid` 路由
- session 绑定
- 包频率限制
- 灰度版本校验
- 服务端推包回写

## 5.2 会话模型

每条连接维护：

```text
Session {
  connId
  sessionId
  accountId
  zoneId
  roleId
  protocolVersion
  messageVersion
  loginState
  sceneNodeId
  battleNodeId
  tags
}
```

## 5.3 路由原则

- `user/player` 默认进 `player-service`
- `map` 进 `scene-service`
- `battle` 进 `battle-service`
- `guild/gchat/mail/team` 进 `social-service`
- `rank` 进 `rank-service`
- 活动域默认进 `activity-service`
- 跨服赛季类域进 `cross-service`

## 6. 模块到服务映射

| 模块 | 目标服务 | 说明 |
|---|---|---|
| `user` | `player-service` | 登录、重连、协议更新、系统消息 |
| `player` | `player-service` | 玩家主状态、昵称、头像、客户端数据、基础能力 |
| `map` | `scene-service` | 入图、切图、移动、飞行、AOI |
| `battle` | `battle-service` | 开战、入战、回放、扫荡、领奖、重连 |
| `guild` | `social-service` | 公会全部子域 |
| `gchat` | `social-service` | 聊天、语音、分享、聊天记录 |
| `mail` | `social-service` | 邮件、附件领取、删除、已读 |
| `team` | `social-service` | 队伍、邀请、列表、阵型 |
| `rank` | `rank-service` | 榜单查询与推送 |
| `grandtournament` | `cross-service` | 强赛季/跨服玩法建议独立 |
| `pvppeak` | `cross-service` | 跨服 PVP |
| `warbandbattle` | `cross-service` | 跨服军团战 |
| 其他活动域 | `activity-service` | 走活动插件体系 |

## 7. 核心消息路由表

以下路由表覆盖第一批开发优先域。

### 7.1 user 模块

| mid | 消息 | 方向 | 网关动作 | 目标服务 | 备注 |
|---|---|---|---|---|---|
| 104 | `ReqUpdateProtocol` | C->S | 直接处理或转发 | `player-service` | 返回协议版本与 JSON |
| 108 | `ResUpdateProtocol` | S->C | 回写连接 | `gateway` | 协议热更新响应 |
| 101 | `ReqAccountLogin` | C->S | 校验连接态后转发 | `player-service` | 区服登录 |
| 114 | `ReqPlatformLogin` | C->S | 需带平台参数 | `player-service` | 平台登录入口 |
| 105 | `ResAccountLogin` | S->C | 绑定 session | `gateway` | 返回角色与重连 token |
| 102 | `ReqAccountReLogin` | C->S | 校验 token | `player-service` | 断线重连 |
| 106 | `ResAccountReLogin` | S->C | 更新连接态 | `gateway` | 断线恢复结果 |
| 109 | `ResUpdateReloginToken` | S->C | 覆盖缓存 token | `gateway` | 周期续签 |
| 113 | `ResAccountKick` | S->C | 先回包再踢线 | `gateway` | 封禁/顶号/维护 |
| 121 | `ReqPlayerEcho` | C->S | 轻量直返 | `gateway` | 心跳或延迟检测 |

### 7.2 player 模块

| mid | 消息 | 方向 | 网关动作 | 目标服务 | 备注 |
|---|---|---|---|---|---|
| 603 | `ReqPlayerHeart` | C->S | 允许网关兜底 | `player-service` | 在线心跳 |
| 604 | `ResPlayerHeart` | S->C | 直接回写 | `gateway` | 心跳响应 |
| 620 | `ReqChangeName` | C->S | 登录后放行 | `player-service` | 改名 |
| 621 | `ResChangeName` | S->C | 回写 | `gateway` | 改名结果 |
| 638 | `ReqCreateRole` | C->S | 未建角可调 | `player-service` | 创建角色 |
| 639 | `ResCreateRole` | S->C | 建角成功回包 | `gateway` | 角色创建结果 |
| 641 | `ReqUpClientData` | C->S | 登录后放行 | `player-service` | 客户端配置回写 |
| 642 | `ResClientData` | S->C | 回写 | `gateway` | 客户端数据下发 |
| 643 | `ReqClientData` | C->S | 登录后放行 | `player-service` | 拉客户端态 |
| 654 | `ReqQueryPlayerDetails` | C->S | 登录后放行 | `player-service` | 查玩家详情 |
| 655 | `ResQueryPlayerDetails` | S->C | 回写 | `gateway` | 玩家详情 |
| 666 | `ReqResourcesReward` | C->S | 限频 | `player-service` | 资源领奖 |
| 667 | `ResResourcesReward` | S->C | 回写 | `gateway` | 资源领奖结果 |
| 672 | `ReqPlayerOneKey` | C->S | 限频 | `player-service` | 一键处理类 |

### 7.3 map 模块

| mid | 消息 | 方向 | 网关动作 | 目标服务 | 备注 |
|---|---|---|---|---|---|
| 203 | `ResMapEnter` | S->C | 回写 | `gateway` | 入图结果 |
| 204 | `ReqMapLoadFinish` | C->S | 校验角色与图一致 | `scene-service` | 客户端场景加载完成 |
| 205 | `ReqMapChange` | C->S | 登录后放行 | `scene-service` | 切图 |
| 207 | `ReqMapRun` | C->S | 强限频 | `scene-service` | 移动 |
| 208 | `ResMapRun` | S->C | 广播目标 AOI | `gateway` | 玩家移动同步 |
| 201 | `ReqMapJump` | C->S | 强限频 | `scene-service` | 跳跃 |
| 202 | `ResMapJump` | S->C | AOI 广播 | `gateway` | 跳跃同步 |
| 216 | `ReqMapStop` | C->S | 强限频 | `scene-service` | 停止 |
| 217 | `ResMapStop` | S->C | AOI 广播 | `gateway` | 停止同步 |
| 219 | `ReqMapStartFly` | C->S | 状态校验 | `scene-service` | 起飞 |
| 220 | `ReqMapFly` | C->S | 强限频 | `scene-service` | 飞行 |
| 221 | `ResMapStartFly` | S->C | AOI 广播 | `gateway` | 起飞同步 |
| 222 | `ResMapFly` | S->C | AOI 广播 | `gateway` | 飞行同步 |
| 225 | `ResMapVisibleObjects` | S->C | 推送快照 | `gateway` | 可见对象同步 |
| 226 | `ReqMapDash` | C->S | 强限频 | `scene-service` | 冲刺 |
| 228 | `ResMapLineInfo` | S->C | 回写 | `gateway` | 线路信息 |
| 299 | `ReqMapMagic` | C->S | 按场景规则校验 | `scene-service` | 地图施法/技能入口 |

### 7.4 battle 模块

| mid | 消息 | 方向 | 网关动作 | 目标服务 | 备注 |
|---|---|---|---|---|---|
| 836 | `ReqStartBattle` | C->S | 登录后放行 | `battle-service` | 开战 |
| 839 | `ResStartBattle` | S->C | 回写 | `gateway` | 开战结果 |
| 863 | `ReqEnterBattle` | C->S | 若有 battleNode 优先转原节点 | `battle-service` | 入战 |
| 834 | `ResEnterBattle` | S->C | 回写 | `gateway` | 入战快照 |
| 816 | `ReqGameBattleInfo` | C->S | 转 battle 节点 | `battle-service` | 拉当前战斗态 |
| 822 | `ReqSkipBattle` | C->S | 限频 | `battle-service` | 跳过 |
| 861 | `ReqSurrenderBattle` | C->S | 限频 | `battle-service` | 投降 |
| 3912 | `ResSurrenderBattle` | S->C | 回写 | `gateway` | 投降结果 |
| 871 | `ReqBattleSweep` | C->S | 校验条件 | `battle-service` | 扫荡 |
| 872 | `ResBattleSweep` | S->C | 回写 | `gateway` | 扫荡结果 |
| 875 | `ReqBattleRewardList` | C->S | 登录后放行 | `battle-service` | 领奖列表 |
| 876 | `ResBattleRewardList` | S->C | 回写 | `gateway` | 列表结果 |
| 879 | `ReqBattleReward` | C->S | 幂等校验 | `battle-service` | 战斗领奖 |
| 805 | `ResBattleResult` | S->C | 回写 | `gateway` | 战斗结果 |
| 859 | `ResBattleSnapShot` | S->C | 回写 | `gateway` | 战斗快照 |
| 874 | `ReqReconnectBattle` | C->S | 绑定原 battle 节点 | `battle-service` | 战斗重连 |
| 877 | `ResBattleError` | S->C | 回写 | `gateway` | 战斗错误 |

### 7.5 gchat/mail/guild/team 模块

| mid | 消息 | 方向 | 网关动作 | 目标服务 | 备注 |
|---|---|---|---|---|---|
| 2501 | `ReqChat` | C->S | 敏感词与频控前置 | `social-service` | 文本聊天 |
| 2502 | `ResChat` | S->C | 推送目标频道 | `gateway` | 文本聊天下发 |
| 2503 | `ReqVoiceChat` | C->S | 校验语音元数据 | `social-service` | 语音消息 |
| 2504 | `ResVoiceChat` | S->C | 推送目标频道 | `gateway` | 语音下发 |
| 2517 | `ReqChatInfo` | C->S | 登录后放行 | `social-service` | 聊天面板初始化 |
| 2518 | `ResChatInfo` | S->C | 回写 | `gateway` | 面板数据 |
| 2524 | `ReqChatShare` | C->S | 分享内容校验 | `social-service` | 卡牌/奖励/阵容分享 |
| 2538 | `ResChatHistory` | S->C | 回写 | `gateway` | 聊天历史 |
| 2701 | `ReqMailInfo` | C->S | 登录后放行 | `social-service` | 邮件列表 |
| 2702 | `ResMailInfo` | S->C | 回写 | `gateway` | 邮件列表下发 |
| 2705 | `ReqMailRead` | C->S | 登录后放行 | `social-service` | 邮件已读 |
| 2707 | `ReqMailReward` | C->S | 幂等校验 | `social-service` | 领取附件 |
| 2708 | `ResMailReward` | S->C | 回写 | `gateway` | 领取结果 |
| 2709 | `ReqMailRemove` | C->S | 登录后放行 | `social-service` | 删除邮件 |
| 4301 | `ReqGuildList` | C->S | 登录后放行 | `social-service` | 公会列表 |
| 4303 | `ReqGuildCreate` | C->S | 资源扣减前置校验 | `social-service` | 创建公会 |
| 4318 | `ReqGuildDetail` | C->S | 登录后放行 | `social-service` | 公会详情 |
| 4319 | `ResGuildDetail` | S->C | 回写 | `gateway` | 公会详情 |
| 4331 | `ReqGuildDonate` | C->S | 幂等校验 | `social-service` | 公会捐献 |
| 4333 | `ResGuildDonateInfo` | S->C | 回写 | `gateway` | 捐献信息 |
| 4337 | `ReqGuildLog` | C->S | 登录后放行 | `social-service` | 公会日志 |
| 4338 | `ResGuildLog` | S->C | 回写 | `gateway` | 公会日志 |
| 4391 | `ReqGuildMailSend` | C->S | 权限校验 | `social-service` | 公会邮件 |
| 6201 | `ReqTeamCreate` | C->S | 登录后放行 | `social-service` | 创建队伍 |
| 6202 | `ReqTeamApply` | C->S | 限频 | `social-service` | 申请队伍 |
| 6207 | `ResTeamInfo` | S->C | 回写 | `gateway` | 队伍详情 |
| 6213 | `ReqTeamList` | C->S | 登录后放行 | `social-service` | 队伍列表 |
| 6214 | `ResTeamList` | S->C | 回写 | `gateway` | 队伍列表 |

## 8. 服务接口设计

## 8.1 SessionRouter

`gateway` 与内部服务之间，建议引入一个轻量 `session-router` 做目标定位。

```proto
service SessionRouter {
  rpc BindSession(BindSessionReq) returns (BindSessionRes);
  rpc UnbindSession(UnbindSessionReq) returns (UnbindSessionRes);
  rpc LocateRole(LocateRoleReq) returns (LocateRoleRes);
  rpc BindSceneNode(BindSceneNodeReq) returns (BindSceneNodeRes);
  rpc BindBattleNode(BindBattleNodeReq) returns (BindBattleNodeRes);
}
```

用途：

- 登录后绑定 `roleId -> sessionId`
- 进入地图后绑定 `roleId -> sceneNodeId`
- 进入战斗后绑定 `roleId -> battleNodeId`
- 推送前查询连接所在网关

## 8.2 PlayerService

```proto
service PlayerFacade {
  rpc UpdateProtocol(UpdateProtocolReq) returns (UpdateProtocolRes);
  rpc PlatformLogin(PlatformLoginReq) returns (PlatformLoginRes);
  rpc AccountLogin(AccountLoginReq) returns (AccountLoginRes);
  rpc AccountReconnect(AccountReconnectReq) returns (AccountReconnectRes);
  rpc CreateRole(CreateRoleReq) returns (CreateRoleRes);
  rpc Heartbeat(PlayerHeartbeatReq) returns (PlayerHeartbeatRes);
  rpc LoadClientData(QueryClientDataReq) returns (QueryClientDataRes);
  rpc SaveClientData(SaveClientDataReq) returns (SaveClientDataRes);
  rpc ChangeName(ChangeNameReq) returns (ChangeNameRes);
  rpc QueryPlayerDetails(QueryPlayerDetailsReq) returns (QueryPlayerDetailsRes);
}
```

关键约束：

- 所有接口必须携带 `roleId/zoneId/sessionId`
- 需要统一返回：
  - `resultCode`
  - `systemMessage`
  - `pushList`

## 8.3 SceneService

```proto
service SceneFacade {
  rpc EnterScene(EnterSceneReq) returns (EnterSceneRes);
  rpc SceneLoadFinish(SceneLoadFinishReq) returns (SceneLoadFinishRes);
  rpc ChangeScene(ChangeSceneReq) returns (ChangeSceneRes);
  rpc Move(MoveReq) returns (MoveRes);
  rpc StopMove(StopMoveReq) returns (StopMoveRes);
  rpc Jump(JumpReq) returns (JumpRes);
  rpc StartFly(StartFlyReq) returns (StartFlyRes);
  rpc Fly(FlyReq) returns (FlyRes);
  rpc Dash(DashReq) returns (DashRes);
  rpc QueryVisibleObjects(QueryVisibleObjectsReq) returns (QueryVisibleObjectsRes);
}
```

关键约束：

- `Move/Stop/Jump/Fly/Dash` 必须由 `scene-service` 自身做坐标纠偏与反作弊校验
- 返回结果不仅包含主响应，还可能带 AOI 广播列表

## 8.4 BattleService

```proto
service BattleFacade {
  rpc StartBattle(StartBattleReq) returns (StartBattleRes);
  rpc EnterBattle(EnterBattleReq) returns (EnterBattleRes);
  rpc QueryBattleInfo(QueryBattleInfoReq) returns (QueryBattleInfoRes);
  rpc SkipBattle(SkipBattleReq) returns (SkipBattleRes);
  rpc SurrenderBattle(SurrenderBattleReq) returns (SurrenderBattleRes);
  rpc SweepBattle(SweepBattleReq) returns (SweepBattleRes);
  rpc ReconnectBattle(ReconnectBattleReq) returns (ReconnectBattleRes);
  rpc QueryBattleRewardList(QueryBattleRewardListReq) returns (QueryBattleRewardListRes);
  rpc ClaimBattleReward(ClaimBattleRewardReq) returns (ClaimBattleRewardRes);
}
```

关键约束：

- 每个角色同时只允许绑定一个有效战斗实例
- `ClaimBattleReward` 要带 `claimKey`
- `ReconnectBattle` 必须返回快照与剩余时间

## 8.5 SocialService

建议对外分子接口，但可在一个进程内实现。

```proto
service ChatFacade {
  rpc SendChat(SendChatReq) returns (SendChatRes);
  rpc SendVoiceChat(SendVoiceChatReq) returns (SendVoiceChatRes);
  rpc SendChatShare(SendChatShareReq) returns (SendChatShareRes);
  rpc QueryChatInfo(QueryChatInfoReq) returns (QueryChatInfoRes);
  rpc QueryChatHistory(QueryChatHistoryReq) returns (QueryChatHistoryRes);
}

service MailFacade {
  rpc QueryMailList(QueryMailListReq) returns (QueryMailListRes);
  rpc ReadMail(ReadMailReq) returns (ReadMailRes);
  rpc ClaimMailReward(ClaimMailRewardReq) returns (ClaimMailRewardRes);
  rpc RemoveMail(RemoveMailReq) returns (RemoveMailRes);
}

service GuildFacade {
  rpc QueryGuildList(QueryGuildListReq) returns (QueryGuildListRes);
  rpc CreateGuild(CreateGuildReq) returns (CreateGuildRes);
  rpc QueryGuildDetail(QueryGuildDetailReq) returns (QueryGuildDetailRes);
  rpc ApplyGuild(ApplyGuildReq) returns (ApplyGuildRes);
  rpc ProcessGuildApply(ProcessGuildApplyReq) returns (ProcessGuildApplyRes);
  rpc DonateGuild(DonateGuildReq) returns (DonateGuildRes);
  rpc QueryGuildLog(QueryGuildLogReq) returns (QueryGuildLogRes);
  rpc SendGuildMail(SendGuildMailReq) returns (SendGuildMailRes);
}

service TeamFacade {
  rpc CreateTeam(CreateTeamReq) returns (CreateTeamRes);
  rpc ApplyTeam(ApplyTeamReq) returns (ApplyTeamRes);
  rpc QueryTeamList(QueryTeamListReq) returns (QueryTeamListRes);
  rpc QueryTeamInfo(QueryTeamInfoReq) returns (QueryTeamInfoRes);
  rpc TeamSet(TeamSetReq) returns (TeamSetRes);
  rpc TeamKick(TeamKickReq) returns (TeamKickRes);
  rpc TeamQuit(TeamQuitReq) returns (TeamQuitRes);
}
```

## 8.6 ActivityService

```proto
service ActivityFacade {
  rpc QueryActivityPanel(QueryActivityPanelReq) returns (QueryActivityPanelRes);
  rpc HandleActivityMessage(HandleActivityMessageReq) returns (HandleActivityMessageRes);
  rpc ClaimActivityReward(ClaimActivityRewardReq) returns (ClaimActivityRewardRes);
  rpc QueryActivityRank(QueryActivityRankReq) returns (QueryActivityRankRes);
}
```

建议：

- 活动协议统一封装成：
  - `activityCode`
  - `mid`
  - `payload`
- 插件内部再解析具体消息

## 9. 服务到客户端的推送模型

所有内部服务不直接持有 socket，只能通过 `gateway push api` 反向推送。

```proto
service GatewayPush {
  rpc PushToRole(PushToRoleReq) returns (PushToRoleRes);
  rpc PushToRoles(PushToRolesReq) returns (PushToRolesRes);
  rpc PushToGuild(PushToGuildReq) returns (PushToGuildRes);
  rpc PushToSceneAoi(PushToSceneAoiReq) returns (PushToSceneAoiRes);
  rpc KickRole(KickRoleReq) returns (KickRoleRes);
}
```

常见场景：

- `scene-service` 广播 `ResMapRun/ResMapStop/ResMapVisibleObjects`
- `battle-service` 推送 `ResBattleSnapShot/ResBattleResult`
- `social-service` 推送 `ResChat/ResMailAdd/ResGuildChange`
- `player-service` 推送 `ResNotice/ResSystemMessage/ResUpdateReloginToken`

## 10. 典型时序

## 10.1 登录时序

```text
Client -> Gateway: 104 ReqUpdateProtocol
Gateway -> PlayerService: UpdateProtocol
PlayerService -> Gateway: 108 ResUpdateProtocol
Client -> Gateway: 114 ReqPlatformLogin
Gateway -> PlayerService: PlatformLogin
PlayerService -> SessionRouter: BindSession
PlayerService -> Gateway: 105 ResAccountLogin
Client -> Gateway: 637 ReqClientLoginSuccess
Gateway -> PlayerService: NotifyLoginSuccess
PlayerService -> SceneService: EnterScene
SceneService -> Gateway: 203 ResMapEnter
```

## 10.2 地图移动时序

```text
Client -> Gateway: 207 ReqMapRun
Gateway -> SceneService: Move
SceneService: 校验坐标/AOI
SceneService -> Gateway: 208 ResMapRun (self + AOI targets)
Gateway -> Nearby Clients: 208 ResMapRun
```

## 10.3 邮件领奖时序

```text
Client -> Gateway: 2707 ReqMailReward
Gateway -> SocialService: ClaimMailReward
SocialService -> PlayerService: GrantReward(claimKey, rewardPayload)
PlayerService: 幂等校验 + 发奖 + 记录流水
PlayerService -> SocialService: success
SocialService -> Gateway: 2708 ResMailReward
Gateway -> Client: 2708 ResMailReward
```

## 10.4 战斗重连时序

```text
Client -> Gateway: 102 ReqAccountReLogin
Gateway -> PlayerService: AccountReconnect
PlayerService -> SessionRouter: LocateRole
PlayerService -> Gateway: 106 ResAccountReLogin
Client -> Gateway: 874 ReqReconnectBattle
Gateway -> BattleService: ReconnectBattle
BattleService -> Gateway: ResBattleSnapShot / ResBattleTime
```

## 11. 网关限流建议

高频消息必须做分级限流：

| 消息类别 | 示例 | 建议 |
|---|---|---|
| 心跳类 | `603/121` | 每连接 2 到 5 秒一次 |
| 地图移动类 | `207/216/220/226` | 滑动窗口限流，超限直接丢弃或纠偏 |
| 聊天类 | `2501/2503/2524` | 按频道和账号双重限流 |
| 领奖类 | `2707/879` | 强幂等，允许重试但不得重复发奖 |
| 队伍/公会操作 | `4303/4331/6201/6202` | 单角色串行化，防重复点击 |

## 12. 错误码与响应约定

建议所有内部服务统一响应结构：

```text
BaseResult {
  code
  message
  retryable
  pushList[]
}
```

其中：

- `code=0` 表示成功
- 业务错误尽量映射为客户端已有 `ResSystemMessage.code`
- 对外推送与主响应拆开，避免一个 RPC 对多个协议包的组装混乱

## 13. 与数据库设计的衔接

这份路由设计与以下持久化表直接对应：

- 登录与会话：
  - `account`
  - `account_device`
  - `account_login_ticket`
- 玩家主状态：
  - `role`
  - `role_profile`
  - `role_currency`
  - `role_feature_state`
  - `inventory_item`
- 地图与战斗：
  - `role_scene_state`
  - `battle_record`
  - `battle_settlement`
- 社交：
  - `guild`
  - `guild_member`
  - `guild_apply`
  - `guild_log`
  - `chat_message`
  - `mail_box`
  - `mail_attachment`
  - `team_room`
  - `team_member`
- 活动与榜单：
  - `activity_instance`
  - `role_activity_state`
  - `activity_reward_claim`
  - `rank_snapshot`

## 14. 后续建议

建议下一步继续补三样东西：

1. `mid -> Go handler` 的代码生成模板
2. `RewardPackage` 与 `ItemMuseumBean` 的统一 JSON/DB schema
3. `gateway / player / scene / battle / social` 五个服务的 proto 文件初稿
