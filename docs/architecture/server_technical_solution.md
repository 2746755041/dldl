# 基于客户端 Dump 的游戏服务端技术实现方案

## 1. 目标与结论

本文基于以下现有资料反推服务端实现边界，并给出一套可落地的现代游戏后端方案：

- `E:\han\tools\frida\dumps\Assembly-CSharp_server_interfaces.md`
- `E:\han\tools\frida\dumps\lua_message_ids.csv`
- `E:\han\tools\frida\dumps\bean_message_register.csv`
- `E:\han\tools\frida\dumps\guild_chat_team_mail_nested_protocol.md`
- `E:\han\tools\frida\dumps\item_museum_chain_protocol.md`
- `C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data\protocol\protocol.json`
- `C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data\setting.config`

从现有客户端可以明确得到几个关键事实：

1. 客户端是 `Unity + C# + Lua` 的混合架构，业务协议大量由 `protocol/protocol.json` 动态描述。
2. 接入分为三层：
   - 平台/登录 HTTP
   - 资源更新/CDN
   - 主游戏 Socket
3. 主游戏 Socket 不是 protobuf，而是“自定义二进制帧 + ZigZag/VarInt 编码”。
4. 已发现核心域至少包括：
   - `user`
   - `player`
   - `map`
   - `battle`
   - `guild`
   - `gchat`
   - `mail`
   - `team`
   - 大量活动和养成域，如 `card`、`soulRing`、`soulbone`、`grandtournament`、`warbandbattle`、`pvppeak` 等。
5. 奖励与分享并不是单一“道具列表”，而是以 `ItemMuseumBean` 为核心的多态容器，适合服务端建成统一奖励聚合模型。

这意味着服务端不适合做成“单体 Web API + 几张表”的传统项目，而应采用：

- 对外使用高并发长连接网关
- 对内采用“领域服务 + Actor/单线程状态机 + 事件总线”的游戏架构
- 用工具链从 `protocol.json` 生成编解码与 DTO
- 以“分区服隔离、跨服聚合、活动插件化”为主线设计

## 2. 对现有客户端的反推

## 2.1 网络与协议事实

从 `Assembly-CSharp_server_interfaces.md` 可以确认：

- 登录、服务器列表、公告等走 HTTP。
- `ServerListUrl`、`ImportServerUrl`、`NoticeURL` 已在 `setting.config` 明确。
- 服务器列表支持 `isZip=true` 的 GZip 文本返回。
- HTTP 侧主要是 QueryString、JSON、Form 和 MD5 签名，没有复杂包体加密。
- Socket 侧存在固定消息如 `104/108/299/2503/2506/2507`，但大部分消息结构来自 Lua/JSON 协议描述。

从 `setting.config` 可以确认当前版本基线：

- `BundleVersion=2.2.3`
- `ProtocolVersion=2.38.8`
- `ServerControlVersion=2.38.8`
- `MessageVersion=2.38.8`
- `ConfigVer=2690`
- `LuaScriptVer=1585`

因此服务端必须把“协议版本管理”当成一等公民，而不是上线后手工兼容。

## 2.2 玩法域与服务边界线索

从 `lua_message_ids.csv` 和 dump 汇总可以看到：

- `map` 域存在：
  - `ReqMapEnter`
  - `ReqMapRun`
  - `ReqMapFly`
  - `ReqMapDash`
  - `ResMapVisibleObjects`
  - `OtherPlayerBean`
  - `MovementBean`
- 说明这是带场景移动、可见对象同步、地图切换的在线玩法，不是纯静态卡牌服。

- `battle` 域存在复杂战报对象：
  - `BattleVo`
  - `CardVo`
  - `BattleActionVo`
  - `BuffVo`
  - `SkillHitVo`
  - `MonitorRoundVO`
- 说明战斗应独立为“可回放、可验证、可异步结算”的战斗域。

- 高频社交域已明确：
  - `guild`
  - `gchat`
  - `mail`
  - `team`
- 这些域已有嵌套 DTO 分析文档，适合优先按独立服务建模。

- 模块统计中高复杂域很多：
  - `card`
  - `soulRing`
  - `soulbone`
  - `soulguide`
  - `grandtournament`
  - `warbandbattle`
  - `pvppeak`
  - `guildbattle`
  - `gameguildattackcity`
- 说明后续活动和玩法扩展会非常频繁，服务端必须具备插件化或模块化装配能力。

## 2.3 奖励模型线索

从 `item_museum_chain_protocol.md` 可确认：

- `ItemMuseumBean` 是“多态奖励容器/附件容器”，不是单纯的普通道具数组。
- 其下至少容纳：
  - `items`
  - `cards`
  - `soulRings`
  - `soulBones`
  - `hiddenWeapons`
  - `godEquipmentBeans`
  - `divineArtifactBeans`
  - `godMentalBeans`
  - 等 21 类槽位

这对服务端很重要：

1. 奖励中心必须统一抽象成 `RewardPackage`。
2. 发奖逻辑不能只做 `item_id + count`。
3. 邮件、聊天分享、活动奖励、GM 发放应共用同一套奖励聚合器和落库规则。

## 3. 推荐技术路线

## 3.1 总体建议

建议采用“Go 主导的分层分服架构”，原因如下：

1. 该类项目连接数高、状态多、对长连接与协程友好，Go 在网关、逻辑服、活动服上比较均衡。
2. 客户端协议为自定义二进制，服务端本就需要自研编解码层，Go 做协议生成器和编解码器效率高。
3. Go 在容器化、Kubernetes、Prometheus 生态成熟，利于后期运维。
4. 若后续有超高频战斗模拟或路径/AOI 压力，再单独引入 Rust/C++ 战斗节点也不晚，不建议一开始多语言分裂。

推荐栈：

- 语言：`Go 1.24+`
- 对外 Socket：`TCP`，自定义编解码
- 对内 RPC：`gRPC`
- 配置中心：`Nacos` 或 `Apollo`
- 服务发现：`etcd` 或直接走 Kubernetes Service
- 缓存：`Redis`
- 主库：`MySQL 8`
- 消息队列：`Kafka`
- 检索分析：`ClickHouse`
- 对象存储：`MinIO / S3`
- 监控：`Prometheus + Grafana + Alertmanager`
- 日志：`Loki` 或 `ELK`
- 链路追踪：`Tempo / Jaeger`
- 部署：`Kubernetes`

## 3.2 为什么不是“全微服务”

不建议一开始把每个玩法都拆成独立进程。更稳妥的路线是：

- 第一阶段采用“分层模块化单体 + 少量核心独立服务”
- 第二阶段把高压力域拆分出来

建议初始拆分：

- `login-api`
- `gateway`
- `player-service`
- `scene-service`
- `battle-service`
- `social-service`
- `activity-service`
- `rank-service`
- `gm-ops`

这样既保留微服务边界，又不会因为服务太多而让联调和运维失控。

## 4. 核心服务架构

## 4.1 逻辑分层

推荐采用四层：

1. 接入层
2. 会话与调度层
3. 领域服务层
4. 存储与异步层

拓扑如下：

```text
[Client]
   |
   +-- HTTP --> [Login API / Platform API]
   |
   +-- TCP  --> [Gateway Cluster]
                    |
                    +--> [Session Router]
                            |
                            +--> [Player Service]
                            +--> [Scene Service]
                            +--> [Battle Service]
                            +--> [Social Service]
                            +--> [Activity Service]
                            +--> [Rank Service]
                            +--> [Mail Service]
                            +--> [Cross Server Hub]
                    |
                    +--> [Kafka Event Bus]
                    +--> [Redis]
                    +--> [MySQL]
                    +--> [ClickHouse / S3]
```

## 4.2 登录与平台服

职责：

- 账号校验
- 服务器列表
- 推荐服/角色服列表
- 公告
- 版本与协议检查
- 登录票据签发
- GM 或运营入口

建议：

- HTTP 层独立成 `login-api`
- 对接平台账号体系时只发短期登录票据，不直接把平台态暴露给网关
- 登录成功后生成：
  - `account_token`
  - `zone_token`
  - `role_login_ticket`

关键点：

- 兼容客户端 `isZip=true` 的服务器列表压缩格式
- `ProtocolVersion / MessageVersion / ConfigVer / LuaScriptVer` 作为准入条件
- 做风控与限流，不要把弱校验完全交给客户端

## 4.3 网关 Gateway

职责：

- TCP 连接管理
- 心跳与断线重连
- 协议解包/封包
- 登录鉴权
- 包频率控制
- 路由到内部服务

设计建议：

- 网关尽量无业务状态，只保留连接态和最轻量 session
- 每个连接绑定：
  - `accountId`
  - `zoneId`
  - `roleId`
  - `protocolVersion`
  - `sessionId`
- 包头解出 `mid` 后，按消息路由表分发到对应服务
- 对外挂和压测风险消息做限频：
  - 地图移动类
  - 聊天类
  - GM 或调试类

实现建议：

- 使用 Go 原生网络库或 `gnet/netpoll` 优化连接管理
- 编解码器由 `protocol.json + dump csv` 自动生成
- 与内部服务通信用 gRPC 或轻量 RPC

## 4.4 Player Service

职责：

- 玩家主状态
- 角色创建
- 背包、货币、养成入口
- 客户端配置状态
- 基础通知与红点
- 玩家数据持久化

建议采用 `Player Actor` 模式：

- 每个在线角色由一个 mailbox/actor 串行处理命令
- 角色状态只在一个 goroutine 内修改
- 跨域操作通过消息投递，不允许多协程直接改同一角色对象

优势：

- 避免并发锁地狱
- 和 MMO/在线游戏常见“单角色串行”模型一致
- 回档、补偿、审计更清晰

## 4.5 Scene Service

职责：

- 地图进入/切换
- 玩家移动
- AOI/可见对象同步
- 怪物与场景对象
- 轻量地图事件

从 `map` 域消息看，必须单独建场景服，而不是把地图同步塞进玩家服。

建议：

- 以“场景实例”为最小调度单元
- 每个场景实例一个 `Scene Actor`
- 负责：
  - 可见对象管理
  - 坐标广播
  - 怪物刷新
  - 路径和冲刺、飞行等状态变更

AOI 可以分阶段实现：

1. 第一版：九宫格或格子索引
2. 第二版：按地图类型切换 AOI 策略
3. 第三版：热点区域分片与动态迁移

## 4.6 Battle Service

职责：

- PVE/PVP 战斗模拟
- 战报生成
- 回放数据
- 结算校验
- 扫荡和托管逻辑

从现有 `BattleVo/CardVo/BattleActionVo/BuffVo/MonitorRoundVO` 看，战斗数据结构复杂，建议独立服务。

推荐模式：

- 客户端只提交开战请求和必要操作
- 服务端为权威战斗源
- 产出：
  - `battle_result`
  - `battle_report`
  - `reward_package`
  - `replay_blob`

建议把战斗拆成两层：

- `battle-match`: 校验阵容、玩法参数、入场条件
- `battle-sim`: 纯模拟与结算

回放存储：

- 热数据放 Redis 或 MySQL JSON
- 长期战报落对象存储或 ClickHouse

## 4.7 Social Service

建议将以下域合并到同一个社交服务进程中：

- 公会 `guild`
- 聊天 `gchat`
- 队伍 `team`
- 邮件 `mail`

原因：

- 这几个域彼此引用频繁
- 都依赖玩家基础信息快照
- 高频写多，适合共享 Redis、消息总线和反垃圾组件

### 公会

职责：

- 公会信息
- 申请列表
- 成员管理
- 公会日志
- 公会邮件
- 公会活跃/分堂/药园等子系统

实现建议：

- `guildId` 为聚合根
- 公会成员变化、职位变化、捐献、日志全部事件化
- 在线态走 Redis，权威态落 MySQL

### 聊天

职责：

- 世界/私聊/公会/队伍频道
- 语音消息元数据
- 分享卡牌/附件
- 离线消息

实现建议：

- 文本消息与语音元数据落库
- 语音文件本体走对象存储
- 聊天分享内容统一转 `RewardPackage` 或 `SharePayload`
- 做敏感词、频控、黑名单、举报链路

### 邮件

职责：

- 系统邮件
- 奖励发放
- 未读状态
- 附件领取

关键点：

- 邮件附件必须兼容 `ItemMuseumBean`
- 附件领取要有幂等锁
- 大批量补偿邮件使用“模板 + 目标人群 + 分发任务”模式

## 4.8 Activity Service

这是本项目的重点。由于模块极多，不能把所有活动写死在主服里。

建议采用“活动基座 + 活动插件”：

- `activity-service` 提供统一接口：
  - 活动开启/关闭
  - 活动配置加载
  - 活动条件校验
  - 活动任务结算
  - 活动奖励下发
  - 活动榜单

- 每个活动模块只实现：
  - 协议处理器
  - 配置解析器
  - 事件订阅器
  - 状态模型
  - 领奖规则

这样适合承载：

- `grandtournament`
- `pvppeak`
- `warbandbattle`
- `newyearcook`
- `cardqualify`
- 各类节日活动

## 4.9 Rank Service

职责：

- 战力榜
- 公会榜
- 活动榜
- 跨服榜

建议：

- Redis 维护实时 TopN
- MySQL/ClickHouse 存全量快照
- 排名结算走异步作业

## 4.10 Cross Server Hub

从 `grandtournament`、`pvppeak`、`warbandbattle` 等模块看，跨服能力应作为基础设施，不应临时拼接。

职责：

- 跨服匹配
- 跨服房间
- 跨服赛季
- 跨服榜单
- 跨服结算与奖励归属

建议：

- 区服内逻辑与跨服逻辑分离
- 角色进入跨服玩法时复制必要快照到跨服域
- 最终结算结果回写原区服

## 5. 项目结构建议

推荐使用单仓库 Monorepo，便于协议生成、统一发布和活动模块共享。

```text
server/
  cmd/
    login-api/
    gateway/
    player-service/
    scene-service/
    battle-service/
    social-service/
    activity-service/
    rank-service/
    gm-ops/
    tools/
      proto-gen/
      config-gen/
      gm-cli/
  internal/
    app/
      bootstrap/
      router/
      middleware/
    gateway/
      codec/
      session/
      ratelimit/
      dispatcher/
    domain/
      player/
      map/
      battle/
      guild/
      chat/
      team/
      mail/
      rank/
      activity/
      cross/
    service/
      player/
      scene/
      battle/
      social/
      activity/
      rank/
    repo/
      mysql/
      redis/
      kafka/
      s3/
    infra/
      config/
      log/
      trace/
      metrics/
      mq/
      cache/
      db/
  api/
    grpc/
    openapi/
  protocol/
    raw/
      protocol.json
      lua_message_ids.csv
      bean_message_register.csv
    generated/
      client_mid.go
      codec_gen.go
      dto_gen.go
      route_gen.go
  configs/
    dev/
    test/
    staging/
    prod/
  deploy/
    helm/
    k8s/
    docker/
    scripts/
  docs/
    architecture/
    protocol/
    ops/
```

## 6. 协议与配置生成链路

这是本项目必须优先建设的基础设施。

## 6.1 协议生成

输入：

- `protocol.json`
- `lua_message_ids.csv`
- `bean_message_register.csv`
- 各类 dump 文档

输出：

- 消息 ID 常量
- Req/Res/Bean DTO
- 编解码器
- 路由注册表
- 协议兼容性校验脚本

建议工作流：

1. 拉取客户端协议文件
2. 生成中间 DSL
3. 生成 Go 代码
4. 自动跑 round-trip 编解码测试
5. 发布协议包到服务端各模块

## 6.2 配置生成

客户端已有 `configzip/2690.xml` 与多类配置资源。

建议建立配置流水线：

1. 策划表转标准 CSV/Excel
2. 服务端生成：
   - JSON
   - Go 静态索引
   - 校验报告
3. 客户端与服务端共享配置版本号
4. 活动配置支持热更新，但基础成长配置需走灰度发布

## 7. 持久化设计

## 7.1 总原则

采用“`MySQL` 为权威库，`Redis` 为在线缓存，`Kafka` 为事件流，`ClickHouse` 为分析库，`S3` 为大对象存储”的组合。

不建议全量事件溯源。更现实的做法是：

- 核心状态使用行式快照持久化
- 关键业务产生领域事件
- 必要时保留操作流水用于补偿和审计

## 7.2 数据分层

### 核心事务库 MySQL

适合存：

- 账号
- 角色主档
- 货币与背包
- 公会
- 邮件元数据
- 活动进度
- 排名快照
- GM 工单和操作记录

建议按区服分库：

- `game_account`
- `game_zone_1001`
- `game_zone_1002`
- `game_social_1001`

### 在线缓存 Redis

适合存：

- session
- 在线玩家快照
- 排行榜 ZSet
- 限流计数器
- 场景临时态
- 聊天频控
- 分布式锁

### 事件流 Kafka

主题建议：

- `player-event`
- `battle-result`
- `guild-event`
- `mail-event`
- `activity-event`
- `audit-event`
- `gm-event`

用途：

- 解耦跨域写入
- 异步榜单与日志分析
- 发奖补偿
- 数据仓库同步

### 分析库 ClickHouse

适合存：

- 登录流水
- 在线统计
- 战斗统计
- 活动参与漏斗
- 经济系统产消
- 聊天审计

### 对象存储 MinIO / S3

适合存：

- 战斗回放
- 语音消息文件
- 大型邮件附件快照
- 运营导表

## 7.3 核心表建议

### 账号与角色

- `account`
- `account_device`
- `role`
- `role_profile`
- `role_currency`
- `role_inventory`
- `role_feature_state`
- `role_client_data`

### 场景与战斗

- `role_scene_state`
- `battle_record`
- `battle_replay_index`
- `battle_settlement`

### 社交

- `guild`
- `guild_member`
- `guild_apply`
- `guild_log`
- `mail_box`
- `mail_attachment`
- `chat_message`
- `chat_offline_box`
- `team_room`
- `team_member`

### 活动

- `activity_instance`
- `role_activity_state`
- `activity_reward_claim`
- `activity_rank_snapshot`

### 运维审计

- `gm_operation_log`
- `payment_order`
- `compensation_job`
- `compensation_target`

## 7.4 保存策略

在线角色建议采用：

- 实时关键写：
  - 扣货币
  - 发奖励
  - 角色创建
  - 充值到账
  - 邮件领取
- 定时刷盘：
  - 每 30 到 120 秒持久化非关键脏数据
- 退出时强刷
- 跨玩法结算点强刷

这样兼顾性能与安全。

## 8. 部署与运维方案

## 8.1 环境划分

- `dev`
- `qa`
- `staging`
- `prod`

建议每个大区服在生产环境独立发布单元，至少做到：

- 按区服隔离配置
- 按区服隔离数据库
- 按区服隔离网关入口

## 8.2 Kubernetes 拓扑

建议：

- `login-api`、`gm-ops`、`rank-service`、`activity-service` 走 Deployment
- `gateway` 走 Deployment + LoadBalancer
- `scene-service` 和 `battle-service` 走独立节点池
- `Redis/Kafka/MySQL` 优先托管版，若自建再用 StatefulSet

分层部署：

- 接入层节点池
- 逻辑层节点池
- 计算层节点池
- 数据层独立集群

## 8.3 发布策略

必须支持版本兼容发布，核心锚点就是客户端已有的：

- `ProtocolVersion`
- `MessageVersion`
- `ConfigVer`
- `LuaScriptVer`

建议流程：

1. 协议生成产物先发布到 staging
2. 做客户端兼容回放测试
3. 先灰度登录服与网关
4. 再灰度逻辑服
5. 活动配置最后生效

高风险模块：

- 登录
- 地图同步
- 奖励结算
- 邮件领取
- 公会职位与跨服结算

## 8.4 监控告警

必须覆盖以下指标：

- 网关连接数
- 每秒收包/发包
- 包解码失败数
- 登录成功率
- 地图服 tick 延迟
- 战斗结算耗时
- Redis 命中率
- MySQL 慢 SQL
- Kafka 积压
- 活动领奖失败率
- 邮件附件幂等冲突数

建议告警分级：

- P1：登录不可用、结算异常、数据库主从故障
- P2：某区服延迟抖动、聊天或公会异常
- P3：活动统计延迟、分析链路积压

## 8.5 日志与审计

所有关键链路必须打结构化日志：

- `traceId`
- `accountId`
- `roleId`
- `zoneId`
- `mid`
- `feature`
- `costMs`
- `resultCode`

GM 操作要强制审计：

- 谁执行
- 对谁执行
- 改了什么
- 原值和新值
- 工单号

## 9. 安全与风控

从客户端可见当前证书校验较弱，服务端必须补强。

建议：

1. 登录票据短时效化，避免长 token 常驻。
2. 网关做重放检测、签名校验、心跳超时与单 IP 限流。
3. 地图移动、聊天、领奖等高频消息做滑动窗口限速。
4. GM 接口单独网络隔离，走双因子与白名单。
5. 充值、发奖、邮件领取全部做幂等键。
6. 客户端只做体验优化，权威判定全部在服务端。

## 10. 研发流程建议

## 10.1 团队分工

建议至少按以下方向拆组：

- 接入与平台
- 核心角色与养成
- 场景与战斗
- 社交与公会
- 活动与跨服
- 数据与运维平台

## 10.2 测试体系

必须建设：

- 协议 round-trip 单测
- 配置校验测试
- 角色事务回归测试
- 地图移动压测
- 战斗回放一致性测试
- 活动结算回归测试
- 网关长连接 soak test

## 10.3 CI/CD

建议流程：

1. 提交代码
2. 生成协议和配置产物
3. 单元测试
4. 集成测试
5. 镜像构建
6. 发布到 staging
7. 自动化冒烟
8. 灰度到 prod

## 11. 分阶段落地路线

## Phase 1：最小可运行版本

目标：

- 账号登录
- 服务器列表
- 创建角色
- 玩家主档
- 地图进入与移动
- 基础战斗
- 邮件与普通奖励
- 世界聊天

对应服务：

- `login-api`
- `gateway`
- `player-service`
- `scene-service`
- `battle-service`
- `social-service`

## Phase 2：正式运营基础版

新增：

- 公会
- 队伍
- 排行榜
- 活动基座
- GM 后台
- 数据分析与补偿工具

## Phase 3：跨服与重活动版

新增：

- `grandtournament`
- `pvppeak`
- `warbandbattle`
- 跨服赛季
- 统一活动插件系统
- 跨服榜与结算

## 12. 最终建议

如果目标是“尽快做出可上线、可扩展的服务端”，最合适的不是一上来做极端微服务，而是：

1. 用 `Go + Gateway + Actor 化逻辑服务` 搭建主框架。
2. 先把 `protocol.json` 和 dump 驱动的协议生成器做出来。
3. 把 `user/player/map/battle/social` 作为第一批核心域。
4. 用 `RewardPackage` 统一承接 `ItemMuseumBean` 相关奖励和分享。
5. 把活动和跨服设计成基础设施，而不是后补功能。

这套方案既贴合当前客户端结构，也能支撑后续大量玩法扩展和运营活动。
