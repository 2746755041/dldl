# RewardPackage / ItemMuseumBean 统一数据模型设计

## 1. 设计目标

客户端已经证明两件事：

1. `ItemMuseumBean` 不是普通道具数组，而是一个多态容器。
2. 奖励、聊天分享、邮件附件、公会奖励并不完全走同一种结构。

因此服务端需要同时满足：

- 对内统一发奖
- 对外兼容 `ItemMuseumBean`
- 对聊天分享兼容“轻量展示”和“完整对象快照”
- 对邮件、公会、活动、战斗都能复用

推荐采用两层模型：

1. 领域层统一用 `RewardPackage`
2. 协议适配层负责 `RewardPackage <-> ItemMuseumBean / ItemKeyValueBean / GuildActivationRewardBean`

## 2. 统一模型

## 2.1 RewardPackage

`RewardPackage` 表示一次完整的奖励或分享负载。

建议字段：

```text
RewardPackage {
  packageType     string
  sourceType      string
  sourceId        string
  claimKey        string
  items           []RewardItem
  ext             map[string]any
}
```

语义：

- `packageType`
  - `reward`
  - `mail_attachment`
  - `chat_share`
  - `preview`
- `sourceType`
  - `battle`
  - `mail`
  - `guild`
  - `activity`
  - `gm`
- `sourceId`
  - 战斗 ID、邮件 ID、活动实例 ID 等
- `claimKey`
  - 幂等键
- `items`
  - 多态奖励实体列表
- `ext`
  - 展示附加信息、来源附加字段

## 2.2 RewardItem

`RewardItem` 表示包内最小原子项。

```text
RewardItem {
  type            string
  objectId        uint64
  prototypeId     int32
  quantity        int64
  bound           bool
  level           int32
  star            int32
  expireAt        int64
  position        int32
  ext             map[string]any
}
```

`type` 建议直接对应 museum 槽位：

- `item`
- `icon`
- `soul_ring`
- `card`
- `soul_bone`
- `hidden_weapon`
- `god_equipment`
- `soul_guide`
- `god_bone`
- `god_hood`
- `soul_ghost`
- `divine_artifact`
- `divine_artifact_gem`
- `soul_core`
- `soul_eddy`
- `monster_origin`
- `god_monster`
- `god_mental`
- `god_mental_piece`
- `deities_rule`
- `six_realms`

## 3. 与 ItemMuseumBean 的映射

## 3.1 基本原则

- `RewardPackage.items` 是扁平结构
- `ItemMuseumBean` 是按槽位分组结构
- 协议输出时按 `type` 分桶再编码

## 3.2 映射关系

| RewardItem.type | ItemMuseumBean 槽位 |
|---|---|
| `icon` | `icons` |
| `item` | `items` |
| `soul_ring` | `soulRings` |
| `card` | `cards` |
| `soul_bone` | `soulBones` |
| `hidden_weapon` | `hiddenWeapons` |
| `god_equipment` | `godEquipmentBeans` |
| `soul_guide` | `soulGuides` |
| `god_bone` | `godBoneBeans` |
| `god_hood` | `godHoodBeans` |
| `soul_ghost` | `soulGhostBeans` |
| `divine_artifact` | `divineArtifactBeans` |
| `divine_artifact_gem` | `divineArtifactGemBeans` |
| `soul_core` | `soulCoreList` |
| `soul_eddy` | `soulEddyList` |
| `monster_origin` | `monsterOriginBeans` |
| `god_monster` | `godMonsterBeans` |
| `god_mental` | `godMentalBeans` |
| `god_mental_piece` | `godMentalPieceBeans` |
| `deities_rule` | `deitiesRules` |
| `six_realms` | `sixRealmses` |

## 3.3 与轻量奖励的关系

不是所有奖励都必须编码成完整 `ItemMuseumBean`。

建议：

- 内部统一仍是 `RewardPackage`
- 输出给客户端时：
  - 邮件附件、聊天分享：优先转 `ItemMuseumBean`
  - 公会激活奖励、普通数值奖励：可转 `ItemKeyValueBean`
  - 面板预览或榜单展示：可只输出 `RewardPreview`

## 4. 三种视图模型

同一份 `RewardPackage`，建议派生三种视图：

### A. RewardGrantView

用于真正入账：

```text
RewardGrantView {
  currencyChanges
  itemCreates
  itemUpdates
  featureChanges
}
```

### B. RewardMuseumView

用于客户端协议输出：

```text
RewardMuseumView {
  itemMuseumBean
}
```

### C. RewardPreviewView

用于排行榜、公会奖励、活动预览：

```text
RewardPreviewView {
  previews[] {
    type
    prototypeId
    quantity
    level
    star
    icon
  }
}
```

## 5. 领域规则

## 5.1 发奖入口统一

所有发奖入口都只调一个统一接口：

```text
GrantReward(roleId, rewardPackage, options)
```

入口来源包括：

- 邮件附件领取
- 战斗结算
- 活动领奖
- 公会奖励
- GM 发放
- 聊天分享落地

## 5.2 幂等规则

`claimKey` 必须满足：

- 同一奖励源全局唯一
- 可重复请求，但只能成功一次
- 失败时能通过 `reward_log` 追溯

推荐格式：

```text
mail:{mailId}:{roleId}
battle:{battleId}:{roleId}:{rewardCode}
activity:{activityId}:{roleId}:{rewardCode}
gm:{jobCode}:{roleId}:{seq}
```

## 5.3 展示与入账解耦

不要直接把客户端传来的 `ItemMuseumBean` 当作权威奖励入账。

正确做法：

1. 客户端输入只作为“分享或展示数据”
2. 服务端根据业务源重建 `RewardPackage`
3. 真正入账只使用服务端权威源

## 6. Go 结构建议

```go
type RewardPackage struct {
    PackageType string         `json:"packageType"`
    SourceType  string         `json:"sourceType"`
    SourceID    string         `json:"sourceId"`
    ClaimKey    string         `json:"claimKey"`
    Items       []RewardItem   `json:"items"`
    Ext         map[string]any `json:"ext,omitempty"`
}

type RewardItem struct {
    Type        RewardItemType `json:"type"`
    ObjectID    uint64         `json:"objectId,omitempty"`
    PrototypeID int32          `json:"prototypeId"`
    Quantity    int64          `json:"quantity,omitempty"`
    Bound       bool           `json:"bound,omitempty"`
    Level       int32          `json:"level,omitempty"`
    Star        int32          `json:"star,omitempty"`
    ExpireAt    int64          `json:"expireAt,omitempty"`
    Position    int32          `json:"position,omitempty"`
    Ext         map[string]any `json:"ext,omitempty"`
}
```

## 7. 数据库存储建议

建议分两层：

- 业务主表保存权威状态
- `role_reward_log.reward_payload`、`mail_attachment.reward_payload` 保存 `RewardPackage JSON`

原则：

- 数据库存原始 `RewardPackage`
- 协议层按需转成 `ItemMuseumBean`
- 不把 21 个 museum 槽位平铺成 21 列

## 8. 与本项目现有表结构的对应

已经和这几个表对齐：

- `inventory_item`
  - 存实例化后的物品或养成对象
- `role_reward_log`
  - 存奖励包原始 JSON 与幂等
- `mail_attachment`
  - 存邮件附件原始奖励包
- `activity_reward_claim`
  - 存活动领奖幂等

## 9. 推荐实现顺序

1. 先实现 `item/icon/card/soul_ring` 这几类高频类型
2. 再补 `soul_bone/god_equipment/god_mental` 等重对象
3. 最后实现完整 `RewardPackage <-> ItemMuseumBean` 双向适配器

## 10. 最终建议

服务端不要直接围绕 `ItemMuseumBean` 设计领域模型，而应该：

- 领域层统一使用 `RewardPackage`
- 持久化层统一保存 `RewardPackage JSON + 实例表`
- 协议层提供 `ItemMuseumBean`、`ItemKeyValueBean`、`RewardPreview` 三种输出适配

这样既兼容现有客户端，又能避免后续玩法扩展时奖励模型失控。
