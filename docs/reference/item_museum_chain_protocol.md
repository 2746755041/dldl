# ItemMuseumBean 链路深挖

## 1. 结论先看

`ItemMuseumBean` 不是单一“道具对象”，而是一个“共享附件容器 / 奖励容器”。

它在当前客户端里主要出现在三类场景：

1. 邮件附件
2. 聊天分享
3. 部分奖励展示

但要注意：

- 公会奖励并不全都走 `ItemMuseumBean`
- 至少有两条并行链路：
  - `ItemMuseumBean`
  - `ItemKeyValueBean` / `GuildActivationRewardBean`

所以服务端建模时，不要把“所有奖励”都硬塞到 `ItemMuseumBean`。

## 2. 入口消息

### A. 邮件

- `2702 ResMailInfo`
  - `infos[].itemMuseum: ItemMuseumBean`
- `2703 ResMailAdd`
  - `mail.itemMuseum: ItemMuseumBean`

### B. 聊天

- `2501 ReqChat`
  - `items: List<ChatItemBean>`
  - `shareItems: List<ItemMuseumBean>`
  - `lineup: ItemKeyValueBean`
- `2502 ResChat`
  - `chatBean.itemInfos: ItemMuseumBean`
  - `shareItems: List<ItemMuseumBean>`
- `2538 ResChatHistory`
  - `resChatList[].resChat.shareItems[]: ItemMuseumBean`

### C. 公会

- `4333 ResGuildDonateInfo`
  - `donateTimes: List<ItemKeyValueBean>`
- `4351 ResGuildActivationPanel`
  - `activationRewardBeans: List<GuildActivationRewardBean>`

结论：

- 邮件附件和聊天分享，核心是 `ItemMuseumBean`
- 公会奖励配置，更多是：
  - `ItemKeyValueBean(itemPrototype, num)`
  - `GuildActivationRewardBean(type, activation, itemPrototypeId, itemCount)`

## 3. ItemMuseumBean 本体

`ItemMuseumBean` 一共有 `21` 个槽位：

1. `icons: List<ItemIconBean>`
2. `items: List<ItemBean>`
3. `soulRings: List<SoulRingBean>`
4. `cards: List<CardBean>`
5. `soulBones: List<SoulBoneVo>`
6. `hiddenWeapons: List<HiddenWeaponVo>`
7. `godEquipmentBeans: List<GodEquipmentBean>`
8. `soulGuides: List<SoulGuideVo>`
9. `godBoneBeans: List<GodBoneBean>`
10. `godHoodBeans: List<GodHoodBean>`
11. `soulGhostBeans: List<SoulGhostBean>`
12. `divineArtifactBeans: List<DivineArtifactBean>`
13. `divineArtifactGemBeans: List<DivineArtifactGemBean>`
14. `soulCoreList: List<SoulCoreVo>`
15. `soulEddyList: List<SoulEddyVo>`
16. `monsterOriginBeans: List<MonsterOriginBean>`
17. `godMonsterBeans: List<GodMonsterBean>`
18. `godMentalBeans: List<GodMentalBean>`
19. `godMentalPieceBeans: List<GodMentalPieceBean>`
20. `deitiesRules: List<DeitiesRuleVo>`
21. `sixRealmses: List<SixRealmsVo>`

可以把它理解成：

- 一个多态奖励包
- 每个槽位代表一种可展示、可传输的对象类型
- 某次附件/分享通常只会填少数几个槽位，不会 21 个全满

## 4. 可直接编码的轻量子类型

这些类型已经足够轻，服务端可以直接按字段实现。

### A. `ItemBean`

- `id: long`
- `prototype: int`
- `num: int`
- `bound: bool`
- `expiredTimeStamp: long`
- `effectiveTime: long`
- `todayUsed: bool`
- `useCount: int`
- `pandoraCards: List<int>`
- `originPrototype: int`
- `param: string`

用途判断：

- 标准道具附件最优先支持它
- 邮件奖励如果只是普通物品，优先走 `items`

### B. `ItemIconBean`

- `id: long`
- `prototype: int`
- `num: int`
- `bound: bool`
- `star: int`
- `icon: int`
- `index: int`
- `iconSourcePrototype: int`

用途判断：

- 更偏展示辅助数据
- 适合客户端需要显示角标、星级、来源时一起带上

### C. `HiddenWeaponVo`

- `id: long`
- `modelId: int`
- `level: int`

### D. `SoulGuideVo`

- `id: long`
- `modelId: int`
- `num: int`
- `bound: bool`
- `starType: int`
- `star: int`

### E. `GodBoneBean`

- `id: long`
- `prototype: int`
- `bound: bool`
- `level: int`
- `partExp: long`
- `lock: bool`
- `unlockTimestamp: long`
- `coreSkillList: List<int>`

### F. `GodHoodBean`

- `id: long`
- `prototype: int`
- `bound: bool`
- `star: int`
- `num: int`

### G. `DivineArtifactGemBean`

- `id: int`
- `level: int`

### H. `SoulCoreVo`

- `id: long`
- `bound: bool`
- `prototype: int`
- `eddyList: List<SoulEddyVo>`
- `position: int`

### I. `SoulEddyVo`

- `id: long`
- `bound: bool`
- `prototype: int`
- `attributeVos: List<ReasonAttributeVo>`
- `xyIntVo: XYIntVo`
- `refineLevel: int`

### J. `MonsterOriginBean`

- `id: long`
- `prototype: int`
- `allMark: List<int>`
- `pos: int`
- `cardId: int`
- `fromLink: bool`
- `unConfirmNewMark: List<int>`

### K. `GodMonsterBean`

- `id: long`
- `prototype: int`
- `level: int`
- `star: int`
- `monsterMainLinkInfo: MonsterMainLinkInfo`

### L. `GodMentalPieceBean`

- `id: long`
- `prototype: int`
- `mixWeigh: int`
- `lock: bool`
- `specialAttr: List<GodMentalAttributeBean>`

## 5. 中重量子类型

这些类型也已经拿到字段签名，但更适合作为单独模块继续实现：

### A. medium

- `GodMentalBean`
  - `10` 字段
- `SoulGhostBean`
  - `11` 字段
- `DeitiesRuleVo`
  - `8` 字段
- `SixRealmsVo`
  - `6` 字段

### B. heavy

- `SoulRingBean`
  - `22` 字段
- `SoulBoneVo`
  - `30` 字段
- `GodEquipmentBean`
  - `21` 字段
- `DivineArtifactBean`
  - `16` 字段
- `CardBean`
  - `52` 字段

这些类型的签名已经在：

- `E:\han\tools\frida\dumps\lua_type_signatures_all.csv`
- `E:\han\tools\frida\dumps\item_museum_direct_children.csv`

如果下一步要补“卡牌分享 / 魂环分享 / 神装附件”这类高价值功能，可以继续顺着这些类型分别深挖。

## 6. 非 ItemMuseumBean 的奖励链

### A. `ItemKeyValueBean`

- `itemPrototype: int`
- `num: int`

用途：

- 更像“配置型奖励”
- 适合表示：奖励原型 + 数量
- 公会捐献次数、布阵分享这类地方都在用

### B. `GuildActivationRewardBean`

- `type: int`
- `activation: int`
- `itemPrototypeId: int`
- `itemCount: int`

用途：

- 公会活跃奖励配置
- 比 `ItemMuseumBean` 更轻
- 更像服务端静态奖励定义，而不是运行时对象容器

## 7. 服务端建议建模

### A. 第一阶段最值得先支持的槽位

如果目标是尽快跑通邮件附件和聊天分享，优先做：

1. `items`
2. `icons`
3. `itemPrototype/itemCount` 风格奖励

原因：

- `ItemBean` 足够表达普通道具
- `ItemIconBean` 足够表达展示信息
- `ItemKeyValueBean` / `GuildActivationRewardBean` 足够表达大部分配置奖励

### B. 推荐 DTO 组织方式

建议服务端把 `ItemMuseumBean` 建成一个“可选槽位容器”：

```text
ItemMuseumDto
  icons?: ItemIconDto[]
  items?: ItemDto[]
  soulRings?: SoulRingDto[]
  cards?: CardDto[]
  ...
```

而不是做成：

- 单字段 `type + payload`

因为客户端现在就是按多列表结构读写的。

### C. 邮件附件建议

邮件先支持：

- `MailBean.itemMuseum.items`
- `MailBean.itemMuseum.icons`

如果附件为空：

- 允许所有列表为空

### D. 聊天分享建议

聊天至少分三种表达方式：

1. `items: List<ChatItemBean>`
   - 轻量引用
   - 只给 `type/itemId`
2. `chatBean.itemInfos: ItemMuseumBean`
   - 单组附加道具
3. `shareItems: List<ItemMuseumBean>`
   - 多组分享内容

所以聊天服务端不要只实现其中一种。

### E. 公会奖励建议

公会先支持两条：

1. `List<ItemKeyValueBean>`
2. `List<GuildActivationRewardBean>`

这一阶段不需要强依赖 `ItemMuseumBean`。

## 8. 配套文件

- `E:\han\tools\frida\dumps\item_museum_slots.csv`
  - `ItemMuseumBean` 的 21 个槽位
- `E:\han\tools\frida\dumps\item_museum_direct_children.csv`
  - 21 个直系子类型的字段数与轻重分类
- `E:\han\tools\frida\dumps\item_museum_usage_paths.csv`
  - 邮件/聊天/公会奖励入口到物品链的使用路径

## 9. 完成度回顾

这一轮我专门从 `ItemMuseumBean` 出发做了递归闭包审计，结果是：

- 可达类型总数：`75`
- 依赖边总数：`100`
- 未解析类型数：`0`

也就是说：

- 从 `ItemMuseumBean` 能递归走到的结构类型，现在都已经找到了定义
- 当前已经没有“这个类型名出现了，但类本身没梳理出来”的遗漏

新增审计文件：

- `E:\han\tools\frida\dumps\item_museum_reachable_types.csv`
  - 从 `ItemMuseumBean` 出发可达的所有类型
- `E:\han\tools\frida\dumps\item_museum_dependency_edges.csv`
  - 类型依赖边
- `E:\han\tools\frida\dumps\item_museum_unresolved_types.csv`
  - 未解析类型，当前为空
- `E:\han\tools\frida\dumps\item_museum_full_paths.csv`
  - `ItemMuseumBean` 全分支递归路径表
- `E:\han\tools\frida\dumps\item_museum_branch_completion.csv`
  - 21 个直系分支的展开统计

深度分布：

- 深度 `0`：`1` 个
- 深度 `1`：`21` 个
- 深度 `2`：`34` 个
- 深度 `3`：`10` 个
- 深度 `4`：`6` 个
- 深度 `5`：`3` 个

结论：

- 结构层面已经梳理完整
- 剩下不完整的部分，不再是“类没找到”，而主要是：
  - 少数字段的人类业务语义
  - 某些复杂子系统的业务规则
  - 自引用链带来的展示复杂度

## 10. 21 个直系分支完成情况

从 `ItemMuseumBean` 的 21 个直系槽位看，当前都已完成结构展开，没有缺失类型。

高价值分支统计：

- `cards`
  - `462` 条展开路径
  - `100` 个对象节点
  - `0` 个缺失类型
  - `2` 个循环截断
  - 最大深度 `7`
- `soulRings`
  - `105` 条展开路径
  - `28` 个对象节点
  - `0` 个缺失类型
  - 最大深度 `5`
- `soulGhostBeans`
  - `120` 条展开路径
  - `30` 个对象节点
  - `0` 个缺失类型
  - 最大深度 `6`
- `godMentalBeans`
  - `76` 条展开路径
  - `10` 个对象节点
  - `0` 个缺失类型
  - 最大深度 `6`
- `godEquipmentBeans`
  - `28` 条展开路径
  - `4` 个对象节点
  - `0` 个缺失类型
  - 最大深度 `4`
- `soulBones`
  - `33` 条展开路径
  - `2` 个对象节点
  - `0` 个缺失类型
  - 最大深度 `3`
- `divineArtifactBeans`
  - `21` 条展开路径
  - `3` 个对象节点
  - `0` 个缺失类型
  - 最大深度 `3`

如果只看“还有哪些没梳理出来”，答案是：

- 类型定义层面：没有
- 剩下只是复杂分支还没写成“面向服务端实现的摘要”

## 11. CardBean 分支

### 11.1 当前位置结论

`CardBean` 现在已经不是“只知道有 52 个字段”，而是它的主要子树也已经挂出来了。

特别是这些分享相关字段都已经能继续展开：

- `attributes: List<AttributeVo>`
- `ringItems: List<SoulRingBean>`
- `ringEightBean: SoulRingEightBean`
- `ringNineBean: SoulRingNineBean`
- `hiddenWeapons: List<HiddenWeaponVo>`
- `levelMasters: List<MasterBean>`
- `yearMasters: List<MasterBean>`
- `qualifyBean: CardQualifyBean`
- `soulBoneVos: List<SoulBoneVo>`
- `talentPoints: List<TalentPointVo>`
- `godEquipmentPrimary: List<GodEquipmentBean>`
- `godEquipmentSecondary: List<GodEquipmentBean>`
- `cardEvoSkillBeans: List<CardEvoSkillBean>`
- `soulGhosts: List<SoulGhostBean>`
- `soulCores: List<SoulCoreVo>`
- `cardTrialBean: CardTrialBean`
- `cardEvoCoreHoleBeans: List<CardEvoCoreHoleBean>`
- `monsterOriginBeans: List<MonsterOriginBean>`
- `cardSoulBoneMarkBean: CardSoulBoneMarkBean`
- `appearanceBuddhaVo: AppearanceBuddhaVo`
- `cardDeitiesBean: CardDeitiesBean`
- `deitiesRuleVos: List<DeitiesRuleVo>`

### 11.2 直接字段

`CardBean` 直系字段共有 `52` 个，最关键的一批是：

- 基础身份
  - `id`
  - `prototype`
  - `level`
  - `levelExp`
  - `star`
  - `miniStar`
  - `quality`
  - `score`
  - `appearance`
- 展示/链接
  - `soulLinkVo`
  - `titleLevel`
  - `sppHeadFrame`
  - `cardRoyalLabel`
- 战斗/属性
  - `attributes`
  - `cardSkills`
  - `talentPoints`
  - `queryStatus`
- 装配/培养
  - `ringItems`
  - `ringEightBean`
  - `ringNineBean`
  - `soulBoneVos`
  - `hiddenWeapons`
  - `godEquipmentPrimary`
  - `godEquipmentSecondary`
  - `soulGhosts`
  - `soulCores`
  - `monsterOriginBeans`
- 特殊系统
  - `qualifyBean`
  - `cardTrialBean`
  - `cardDeitiesBean`
  - `appearanceBuddhaVo`
  - `deitiesRuleVos`

### 11.3 回包建议

如果要让“卡牌分享附件”更完整可回包，结构上至少要保证以下列表/对象都按协议顺序存在：

- `attributes`
- `ringItems`
- `hiddenWeapons`
- `cardSkills`
- `qualifyBean`
- `soulBoneVos`
- `talentPoints`
- `godEquipmentPrimary`
- `godEquipmentSecondary`
- `soulGhosts`
- `soulCores`
- `monsterOriginBeans`
- `cardDeitiesBean`
- `deitiesRuleVos`

即便暂时没有数据，也更稳妥的做法是：

- 数值字段填默认值
- 列表字段回空列表
- Bean 字段回默认空对象

而不是擅自删字段。

### 11.4 还剩下什么

`CardBean` 结构上已经梳理出来了。

剩下更深的工作，不是“字段不知道”，而是如果你要追求高保真分享，需要继续往下做这些子系统自己的业务值：

- `CardQualifyBean`
- `CardDeitiesBean`
- `CardSoulBoneMarkBean`
- `AppearanceBuddhaVo`
- `SoulGhostBean`
- `GodEquipmentBean`
- `SoulBoneVo`

## 12. SoulRingBean 分支

### 12.1 当前位置结论

`SoulRingBean` 已经能支撑“单个魂环分享 / 卡牌内镶嵌魂环回包”。

它的关键扩展结构也都已找到：

- `attributeVos: List<ReasonAttributeVo>`
- `polyRing: PolyRingBean`
- `evolutionItems: List<ItemKeyValueBean>`
- `deifyRing: DeifyRingBean`
- `pkDeifyRing: DeifyRingBean`
- `forceSource: ForceSourceRingBean`
- `mutate: SoulRingMutateBean`
- `soulRingPredecessorBean: SoulRingPredecessorBean`
- `soulRingAuraBean: SoulRingAuraBean`
- `soulRingAuraMergeVos: List<SoulRingAuraMergeVo>`
- `superFerocityBean: SuperFerocityBean`

### 12.2 直接字段

`SoulRingBean` 的 `22` 个直系字段已经齐了：

- `id`
- `bound`
- `prototype`
- `position`
- `exp`
- `level`
- `lock`
- `cardModelId`
- `cardQuality`
- `attributeVos`
- `share`
- `polyRing`
- `evolutionItems`
- `deifyRing`
- `pkDeifyRing`
- `forceSource`
- `mutate`
- `soulRingPredecessorBean`
- `soulRingAuraBean`
- `soulRingAuraMergeVos`
- `superFerocityBean`
- `godSoulRingBreakId`

### 12.3 回包建议

如果你要支持更完整的魂环分享，至少要让这些对象按顺序可读：

- `attributeVos`
- `polyRing`
- `evolutionItems`
- `deifyRing`
- `pkDeifyRing`
- `forceSource`
- `mutate`
- `soulRingPredecessorBean`
- `soulRingAuraBean`
- `soulRingAuraMergeVos`
- `superFerocityBean`

其中最有“展示感”的几块是：

- `attributeVos`
- `deifyRing`
- `soulRingAuraBean`
- `superFerocityBean`

### 12.4 循环点

当前唯一需要特别注意的自引用链是：

- `mutate.link -> SoulRingBean`

这也是为什么 `cards` 与 `soulRings` 分支审计里会出现循环截断。

结论不是“少了字段”，而是：

- 类型已经齐了
- 但实现服务端 DTO 时要避免对象无限递归

更安全的处理方式是：

- 在实现层做引用截断
- 或者在分享场景里让 `mutate.link` 只保留最小必要字段

## 13. 这次的最终结论

如果问题是：

- “是否所有分支和类都梳理完成了？”

当前答案是：

- `ItemMuseumBean` 可达的结构类型，已经全部梳理完成
- 没有剩余“类型未找到”的分支

如果问题是：

- “还有哪些没梳理出来？”

当前答案是：

- 结构层面没有遗漏
- 剩下的是业务语义和运行时取值，不是类结构缺失
