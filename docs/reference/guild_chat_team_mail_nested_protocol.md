# guild/chat/team/mail 高频包递归展开

## 1. 范围

这份文档只聚焦 4 个高频业务模块：

- `guild`
- `gchat`
- `team`
- `mail`

目标不是再列一次消息号，而是把常用 `Req/Res` 的嵌套结构继续往下展开，尽量还原到“可以直接照着写服务端 DTO / 序列化器”的程度。

配套导出文件：

- `E:\han\tools\frida\dumps\lua_hot_packets_expanded.csv`
  - 高频根消息递归展开路径表
- `E:\han\tools\frida\dumps\lua_hot_packets_expanded_summary.csv`
  - 每个高频根消息的展开统计
- `E:\han\tools\frida\dumps\lua_type_signatures_all.csv`
  - 全量非 `Req/Res` 类型签名
- `E:\han\tools\frida\dumps\lua_type_fields_all.csv`
  - 全量非 `Req/Res` 字段表

递归策略：

- 递归深度到第 `4` 层
- `ItemMuseumBean`、`CardBean` 视为重型容器，当前只展开到对象节点，不再无限往下钻
- 这样更适合先搭主业务服务端，而不是先把装备/卡牌子系统全部做完

## 2. chat

### 2.1 高频根消息

- `2501 ReqChat`
- `2502 ResChat`
- `2503 ReqVoiceChat`
- `2504 ResVoiceChat`
- `2518 ResChatInfo`
- `2524 ReqChatShare`
- `2538 ResChatHistory`

### 2.2 直接可编码的主结构

- `ReqChat`
  - `chatType:int`
  - `targetId:long`
  - `noticeId:int`
  - `clientLink:string`
  - `stringParams:List<string>`
  - `hideParams:List<string>`
  - `intParams:List<int>`
  - `items:List<ChatItemBean>`
  - `param:string`
  - `playerList:List<long>`
  - `shareItems:List<ItemMuseumBean>`
  - `faceEmoji:int`
  - `lineup:ItemKeyValueBean`
- `ResChat`
  - `chatType:int`
  - `playerInfo:ChatPlayerBean`
  - `targetInfo:ChatPlayerBean`
  - `chatBean:ChatBean`
  - `shareItems:List<ItemMuseumBean>`
  - `lineup:LineupReferenceBean`
- `ReqVoiceChat`
  - `chatType:int`
  - `targetId:long`
  - `duration:short`
  - `voiceDataUrl:string`
  - `content:string`
  - `voiceType:byte`
  - `param:string`
- `ResVoiceChat`
  - `chatType:int`
  - `voiceId:long`
  - `playerInfo:ChatPlayerBean`
  - `targetInfo:ChatPlayerBean`
  - `duration:short`
  - `voiceType:byte`
  - `voiceDataUrl:string`
  - `content:string`
  - `param:string`
  - `sendMsgTime:long`

### 2.3 关键嵌套 Bean

- `ChatBean`
  - `noticeId:int`
  - `clientLink:string`
  - `stringParams:List<string>`
  - `intParams:List<int>`
  - `hideParams:List<string>`
  - `itemInfos:ItemMuseumBean`
  - `param:string`
  - `playerNameParams:List<PlayerNameBean>`
  - `faceEmoji:int`
  - `sendMsgTime:long`
- `ChatPlayerBean`
  - `nameHeadBean:PlayerNameHeadBean`
  - `playerId:long`
  - `name:string`
  - `headFrame:int`
  - `level:int`
  - `server:int`
  - `serverName:string`
  - `vipLevel:int`
  - `vipShow:bool`
  - `appearance:int`
  - `wholePeopleTitleBriefBean:WholePeopleTitleBriefBean`
  - `braveBack:bool`
  - `grandTournamentTitleBriefBean:GrandTournamentTitleBriefBean`
  - `chatBubble:int`
- `PrivateChatPlayerBean`
  - `playerInfo:ChatPlayerBean`
  - `list:List<PrivateChatOfflineBean>`
- `PrivateChatOfflineBean`
  - `chatBean:ChatBean`
  - `time:long`
  - `voiceBean:PrivateChatVoiceBean`
  - `markRead:bool`
  - `selfSend:bool`
- `PrivateChatVoiceBean`
  - `voiceId:long`
  - `duration:short`
  - `voiceDataUrl:string`
  - `voiceType:byte`
  - `content:string`
- `ChatHistory`
  - `type:int`
  - `resChat:ResChat`
  - `resVoiceChat:ResVoiceChat`
  - `sendMsgTime:long`

### 2.4 服务端实现建议

- `ChatHistory.type`
  - 可以当成判别字段
  - `0 = 文字聊天`
  - `1 = 语音聊天`
- `shareItems` / `itemInfos`
  - 当前都落在 `ItemMuseumBean`
  - 第一阶段可以先当共享附件容器处理
- 聊天玩家身份信息
  - 统一复用 `PlayerNameHeadBean`
  - 不要在聊天模块里再拆一套独立玩家展示 DTO

## 3. guild

### 3.1 高频根消息

- `4302 ResGuildList`
- `4314 ResGuildApplyList`
- `4319 ResGuildDetail`
- `4333 ResGuildDonateInfo`
- `4338 ResGuildLog`
- `4351 ResGuildActivationPanel`
- `4362 ResGuildHelpPanelMessage`
- `4370 ResGuildBranchPanelMessage`
- `4375 ResGuildMedicinePanel`
- 以及简单请求：
  - `4303 ReqGuildCreate`
  - `4310 ReqGuildSetting`
  - `4391 ReqGuildMailSend`
  - `4393 ReqGuildOrderSend`

### 3.2 直接可编码的主结构

- `ResGuildList`
  - `guilds:List<GuildBean>`
  - `applyList:List<long>`
  - `lastOnekeyTime:long`
  - `forbidEnterTime:long`
- `ResGuildApplyList`
  - `applyList:List<GuildApplyBean>`
- `ResGuildDetail`
  - `guildBean:GuildBean`
  - `fund:long`
  - `myMemberBean:GuildMemberBean`
  - `members:List<GuildMemberBean>`
  - `noticeAlterTimes:int`
  - `agentPresident:byte`
  - `badgeChangeTimes:int`
  - `expBeans:List<GuildExpBean>`
  - `guildCommonInfoBean:GuildCommonInfoBean`
  - `myGuildGroup:PlayerGuildGroupInfo`
- `ResGuildDonateInfo`
  - `donateTimes:List<ItemKeyValueBean>`
- `ResGuildLog`
  - `logs:List<GuildLogTypeBean>`
- `ResGuildActivationPanel`
  - `infoList:List<GuildActivationInfo>`
  - `receivedList:List<int>`
  - `guildActivation:int`
  - `myActivation:int`
  - `guildWeekActivation:int`
  - `myWeekActivation:int`
  - `myHistoryActivation:int`
  - `bonusCount:int`
  - `bonusReceived:bool`
  - `activationRewardBeans:List<GuildActivationRewardBean>`
- `ResGuildHelpPanelMessage`
  - `lists:List<GuildHelpBean>`
- `ResGuildBranchPanelMessage`
  - `guildBranchBeans:List<GuildBranchBean>`
- `ResGuildMedicinePanel`
  - `holeBeans:List<GuildMedicineHoleBean>`
  - `medicineBeans:List<GuildMedicineBean>`
  - `wateringCount:int`

### 3.3 关键嵌套 Bean

- `GuildBean`
  - `id:long`
  - `name:string`
  - `badge:int`
  - `level:int`
  - `members:int`
  - `presidentId:long`
  - `presidentName:string`
  - `minLevel:int`
  - `minScore:int`
  - `declaration:string`
  - `presidentDeclaration:string`
  - `notice:string`
  - `expiredMaintenanceDay:int`
  - `forbidEnterTimestamp:long`
- `GuildApplyBean`
  - `playerId:long`
  - `playerName:string`
  - `server:int`
  - `level:int`
  - `fightPower:long`
- `GuildMemberBean`
  - `playerId:long`
  - `name:string`
  - `position:int`
  - `level:int`
  - `fightPower:long`
  - `todayContribution:long`
  - `contribution:long`
  - `historyContribution:long`
  - `activation:long`
  - `historyActivation:long`
  - `online:bool`
  - `logoutTime:long`
  - `godPrimary:int`
  - `godSecondary:int`
  - `playerNameHeadBean:PlayerNameHeadBean`
- `GuildCommonInfoBean`
  - `useGuildMail:int`
  - `canUseGuildMail:bool`
  - `canUseGuildOrder:bool`
- `PlayerGuildGroupInfo`
  - `groupId:long`
  - `groupName:string`
  - `groupPosition:int`
- `GuildLogTypeBean`
  - `type:int`
  - `list:List<GuildLogBean>`
- `GuildLogBean`
  - `time:long`
  - `logs:MailGlobalBean`
- `GuildActivationInfo`
  - `id:int`
  - `progress:long`
- `GuildActivationRewardBean`
  - `type:int`
  - `activation:int`
  - `itemPrototypeId:int`
  - `itemCount:int`
- `GuildHelpBean`
  - `type:int`
  - `versionId:long`
  - `helpId:long`
  - `helpSourceId:long`
  - `helpSourceName:string`
  - `helpName:string`
  - `remainRewardTime:int`
  - `helpStatus:int`
  - `otherParams:List<string>`
- `GuildBranchBean`
  - `branchType:int`
  - `branchMasterId:PlayerNameHeadBean`
  - `level:int`
- `GuildMedicineHoleBean`
  - `holeId:int`
  - `medicineId:int`
  - `plantCount:int`
  - `startTime:long`
  - `wateringPlayer:PlayerNameHeadBean`
  - `cards:List<long>`
  - `obtainWaterCount:int`
  - `needWater:bool`
- `GuildMedicineBean`
  - `holeId:int`
  - `medicine:int`
  - `wateringCount:int`
  - `playerInfo:PlayerNameHeadBean`
  - `startTime:long`
  - `hasWater:bool`

### 3.4 服务端实现建议

- 公会日志复用 `MailGlobalBean`
  - 本质像“国际化模板 + 参数”
  - 不要把日志直接建成固定字符串
- `myMemberBean` 与 `members[]`
  - 结构相同
  - 只是前者强调“当前玩家对应成员记录”
- `myGuildGroup`
  - 已经能确定只有 `groupId/groupName/groupPosition`
  - 不必再猜更多字段

## 4. team

### 4.1 高频根消息

- `6204 ResCanInviteList`
- `6207 ResTeamInfo`
- `6214 ResTeamList`
- `6218 ResReceiveTeamInvite`
- `6223 ResTeamBattlePanel`
- `6230 ResTeamFormationPanel`
- 以及简单请求：
  - `6201 ReqTeamCreate`
  - `6202 ReqTeamApply`
  - `6216 ReqTeamSet`

### 4.2 直接可编码的主结构

- `ResCanInviteList`
  - `relationType:int`
  - `players:List<TeamInviteVo>`
- `ResTeamInfo`
  - `teamVo:TeamVo`
  - `update:bool`
- `ResTeamList`
  - `type:int`
  - `dungeonId:int`
  - `teams:List<TeamVo>`
- `ResReceiveTeamInvite`
  - `teamId:long`
  - `inviteTime:long`
  - `type:int`
  - `dungeonId:int`
  - `miniVo:PlayerMiniVo`
- `ResTeamBattlePanel`
  - `teamBattleVos:List<TeamBattleVo>`
- `ResTeamFormationPanel`
  - `teamFormationList:List<TeamFormationVo>`

### 4.3 关键嵌套 Vo

- `TeamVo`
  - `id:long`
  - `type:int`
  - `dungeonId:int`
  - `freedomApply:bool`
  - `fightPowerLimit:long`
  - `members:List<TeamMemberVo>`
- `TeamMemberVo`
  - `playerMiniVo:PlayerMiniVo`
  - `dungeonPrototypeId:int`
  - `type:byte`
  - `index:int`
  - `state:byte`
  - `hosting:bool`
  - `help:bool`
  - `online:bool`
  - `battleId:int`
  - `position:int`
  - `paramList:List<int>`
  - `intParam:int`
- `TeamInviteVo`
  - `inviteTime:long`
  - `playerBriefVo:PlayerBriefVo`
- `PlayerBriefVo`
  - `miniVo:PlayerMiniVo`
  - `lastLoginTime:long`
  - `lastLogoutTime:long`
  - `likeNum:long`
- `PlayerMiniVo`
  - `nameHeadBean:PlayerNameHeadBean`
  - `fightPower:long`
  - `braceFightPower:long`
  - `isRobot:bool`
- `TeamBattleVo`
  - `teamVo:TeamMemberVo`
  - `battleId:int`
- `TeamFormationVo`
  - `playerMiniVo:PlayerMiniVo`
  - `cardLists:List<CardMiniVo>`
  - `score:long`
  - `position:int`
  - `isAddition:bool`
  - `extraAttrVos:List<CardFormationExtraAttrVo>`

### 4.4 服务端实现建议

- `6203`
  - 目前确认有重复号
  - `ReqCanInviteList`
  - `ReqTeamAgree`
  - 服务端分发逻辑不要假设消息号全局唯一
- `TeamVo`、`TeamMemberVo`
  - 足够支撑组队主面板、列表、邀请和战斗面板
- `TeamFormationVo`
  - 已经可以做展示层接口
  - 但 `CardMiniVo` / `CardFormationExtraAttrVo` 如果暂时不做战斗深逻辑，可以先做最小可回包版本

## 5. mail

### 5.1 高频根消息

- `2702 ResMailInfo`
- `2703 ResMailAdd`
- `2705 ReqMailRead`
- `2707 ReqMailReward`
- `2709 ReqMailRemove`

### 5.2 直接可编码的主结构

- `ResMailInfo`
  - `infos:List<MailBean>`
- `ResMailAdd`
  - `mail:MailBean`
- `ReqMailRead`
  - `mailId:long`
- `ReqMailReward`
  - `mailIds:List<long>`
- `ReqMailRemove`
  - `mailIds:List<long>`

### 5.3 关键嵌套 Bean

- `MailBean`
  - `id:long`
  - `title:MailGlobalBean`
  - `content:MailGlobalBean`
  - `type:byte`
  - `mailRead:bool`
  - `alreadyReward:bool`
  - `sendTime:long`
  - `overdueTime:long`
  - `itemMuseum:ItemMuseumBean`
  - `sender:PlayerNameHeadBean`
  - `senderGuildPosition:int`
  - `senderGuildGroupName:string`
  - `braveBackMail:bool`
- `MailGlobalBean`
  - `systemId:int`
  - `stringParams:List<string>`
  - `intParams:List<int>`

### 5.4 服务端实现建议

- `MailGlobalBean`
  - 很像一套“文案模板 + 参数”
  - 更适合服务端做国际化模板号，而不是直接发最终字符串
- `itemMuseum`
  - 依然是重型共享容器
  - 第一阶段可以先只保证附件为空或只发简单道具

## 6. 共享建模建议

### A. `LusuoLong`

- 服务端建议统一映射成 `int64`
- Socket 层序列化时按客户端现有 `VarInt/ZigZag` 规则写入

### B. `PlayerNameHeadBean`

这是目前社交展示层最核心的共享 DTO，贯穿：

- 聊天
- 公会
- 邮件
- 组队

建议在服务端里单独建一个公共结构，不要每个模块重复定义。

### C. `ItemMuseumBean`

这是道具/卡牌/魂环等共享容器，不适合在当前阶段一次做完。

建议分阶段：

1. 主业务先跑通
2. `ItemMuseumBean` 先支持空列表 / 最小道具列表
3. 后续再补 `cards/soulRings/soulBones/...`

### D. `MailGlobalBean`

聊天日志、公会日志、邮件正文都带有“模板号 + 参数”的味道。

建议服务端统一抽象成：

- `systemId`
- `stringParams`
- `intParams`

这样后面无论是邮件还是日志，都可以复用一套模板生成逻辑。
