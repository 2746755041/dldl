-- 数据库表结构初稿
-- 项目：dldlserver
-- 说明：
-- 1. 本稿以 MySQL 8 为权威事务库，Redis/Kafka/ClickHouse/S3 由应用层补齐。
-- 2. 按“大账号中心 + 分区服库 + 社交库 + 运营库”组织。
-- 3. 目标是先覆盖 user/player/map/battle/guild/gchat/mail/team/activity/ops 核心域。
-- 4. 统一使用 utf8mb4、InnoDB、DATETIME(3)、BIGINT 无符号主键。

SET NAMES utf8mb4;

-- =========================================================
-- 0. 建库建议
-- =========================================================
-- game_account         账号中心
-- game_zone_1001       1001 区角色与核心玩法
-- game_social_1001     1001 区社交域
-- game_activity_1001   1001 区活动域
-- game_ops             运营与审计

-- =========================================================
-- 1. 账号中心库：game_account
-- =========================================================

CREATE TABLE IF NOT EXISTS account (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '账号ID',
  platform            VARCHAR(32)     NOT NULL COMMENT '平台，如 37wan',
  platform_account    VARCHAR(128)    NOT NULL COMMENT '平台侧账号',
  publisher           VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '发行标识',
  gid                 VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '游戏ID',
  pid                 VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '渠道ID',
  register_ip         VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '注册IP',
  register_device_id  VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '首次注册设备',
  status              TINYINT         NOT NULL DEFAULT 1 COMMENT '1正常 2封禁 3冻结',
  ban_reason          VARCHAR(255)    NOT NULL DEFAULT '',
  ban_expire_at       DATETIME(3)     NULL DEFAULT NULL,
  last_login_at       DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_platform_account (platform, platform_account),
  KEY idx_status (status),
  KEY idx_last_login_at (last_login_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账号主表';

CREATE TABLE IF NOT EXISTS account_device (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  account_id          BIGINT UNSIGNED NOT NULL,
  device_id           VARCHAR(128)    NOT NULL DEFAULT '' COMMENT 'imei/adid/clickTraceId 归一化',
  mobile_model        VARCHAR(128)    NOT NULL DEFAULT '',
  os                  VARCHAR(32)     NOT NULL DEFAULT '',
  os_version          VARCHAR(64)     NOT NULL DEFAULT '',
  phone_brand         VARCHAR(64)     NOT NULL DEFAULT '',
  emulator            TINYINT         NOT NULL DEFAULT 0 COMMENT '0否 1是',
  trusted_level       TINYINT         NOT NULL DEFAULT 0 COMMENT '0未知 1可信 2风控',
  first_login_ip      VARCHAR(64)     NOT NULL DEFAULT '',
  last_login_ip       VARCHAR(64)     NOT NULL DEFAULT '',
  first_login_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  last_login_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_account_device (account_id, device_id),
  KEY idx_device_id (device_id),
  KEY idx_last_login_at (last_login_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账号设备表';

CREATE TABLE IF NOT EXISTS account_zone_role (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  account_id          BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL COMMENT '区服ID',
  role_id             BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
  role_name           VARCHAR(64)     NOT NULL DEFAULT '',
  role_level          INT             NOT NULL DEFAULT 1,
  last_login_at       DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_account_zone (account_id, zone_id),
  UNIQUE KEY uk_zone_role (zone_id, role_id),
  KEY idx_role_name (role_name),
  KEY idx_last_login_at (last_login_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账号与区服角色映射';

CREATE TABLE IF NOT EXISTS account_login_ticket (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  account_id          BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL DEFAULT 0,
  ticket              VARCHAR(128)    NOT NULL COMMENT '登录票据',
  session_id          VARCHAR(64)     NOT NULL DEFAULT '',
  protocol_version    VARCHAR(32)     NOT NULL DEFAULT '',
  client_version      VARCHAR(32)     NOT NULL DEFAULT '',
  expire_at           DATETIME(3)     NOT NULL,
  used                TINYINT         NOT NULL DEFAULT 0,
  client_ip           VARCHAR(64)     NOT NULL DEFAULT '',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_ticket (ticket),
  KEY idx_account_zone (account_id, zone_id),
  KEY idx_expire_at (expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='登录票据';

-- =========================================================
-- 2. 区服核心库：game_zone_1001
-- =========================================================

CREATE TABLE IF NOT EXISTS role (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
  account_id          BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  name                VARCHAR(64)     NOT NULL,
  level               INT             NOT NULL DEFAULT 1,
  exp                 BIGINT          NOT NULL DEFAULT 0,
  vip_level           INT             NOT NULL DEFAULT 0,
  career              INT             NOT NULL DEFAULT 0,
  gender              TINYINT         NOT NULL DEFAULT 0,
  head_id             INT             NOT NULL DEFAULT 0,
  head_frame_id       INT             NOT NULL DEFAULT 0,
  signature           VARCHAR(255)    NOT NULL DEFAULT '',
  status              TINYINT         NOT NULL DEFAULT 1 COMMENT '1正常 2删除 3封禁',
  online_state        TINYINT         NOT NULL DEFAULT 0 COMMENT '0离线 1在线',
  total_power         BIGINT          NOT NULL DEFAULT 0,
  last_login_at       DATETIME(3)     NULL DEFAULT NULL,
  last_logout_at      DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_zone_name (zone_id, name),
  KEY idx_account_id (account_id),
  KEY idx_level (level),
  KEY idx_total_power (total_power),
  KEY idx_last_login_at (last_login_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色主表';

CREATE TABLE IF NOT EXISTS role_profile (
  role_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  language_code       VARCHAR(16)     NOT NULL DEFAULT 'zh_CN',
  skip_init_story     TINYINT         NOT NULL DEFAULT 0,
  main_city_loaded    TINYINT         NOT NULL DEFAULT 0,
  title_id            INT             NOT NULL DEFAULT 0,
  appearance_id       INT             NOT NULL DEFAULT 0,
  server_name         VARCHAR(64)     NOT NULL DEFAULT '',
  client_data_json    JSON            NULL COMMENT '客户端自定义态',
  ext_json            JSON            NULL COMMENT '预留扩展字段',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (role_id),
  KEY idx_zone_id (zone_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色扩展资料';

CREATE TABLE IF NOT EXISTS role_currency (
  role_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  gold                BIGINT          NOT NULL DEFAULT 0,
  diamond             BIGINT          NOT NULL DEFAULT 0,
  bound_diamond       BIGINT          NOT NULL DEFAULT 0,
  stamina             BIGINT          NOT NULL DEFAULT 0,
  guild_contribution  BIGINT          NOT NULL DEFAULT 0,
  arena_score         BIGINT          NOT NULL DEFAULT 0,
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (role_id),
  KEY idx_zone_id (zone_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色货币表';

CREATE TABLE IF NOT EXISTS role_feature_state (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  role_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  feature_code        VARCHAR(64)     NOT NULL COMMENT '如 card, soulRing, playerLock',
  version             INT             NOT NULL DEFAULT 0,
  state_json          JSON            NOT NULL COMMENT '该玩法聚合态快照',
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_role_feature (role_id, feature_code),
  KEY idx_zone_feature (zone_id, feature_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色玩法状态快照';

CREATE TABLE IF NOT EXISTS inventory_item (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '物品实例ID',
  role_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  museum_type         VARCHAR(64)     NOT NULL DEFAULT 'item' COMMENT '映射 ItemMuseumBean 槽位',
  prototype_id        INT             NOT NULL DEFAULT 0,
  item_num            BIGINT          NOT NULL DEFAULT 1,
  bound               TINYINT         NOT NULL DEFAULT 0,
  star                INT             NOT NULL DEFAULT 0,
  level               INT             NOT NULL DEFAULT 0,
  lock_flag           TINYINT         NOT NULL DEFAULT 0,
  expire_at           DATETIME(3)     NULL DEFAULT NULL,
  position            INT             NOT NULL DEFAULT 0 COMMENT '背包格子或槽位',
  ext_json            JSON            NULL COMMENT '不同 museum_type 的个性字段',
  deleted             TINYINT         NOT NULL DEFAULT 0,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_role_type (role_id, museum_type),
  KEY idx_role_prototype (role_id, prototype_id),
  KEY idx_zone_role_deleted (zone_id, role_id, deleted),
  KEY idx_expire_at (expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='背包与多态奖励实例表';

CREATE TABLE IF NOT EXISTS role_reward_log (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  role_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  source_type         VARCHAR(64)     NOT NULL COMMENT 'mail/activity/battle/gm/chat_share',
  source_id           VARCHAR(128)    NOT NULL DEFAULT '',
  reward_key          VARCHAR(128)    NOT NULL COMMENT '幂等键',
  reward_payload      JSON            NOT NULL COMMENT 'RewardPackage 序列化',
  status              TINYINT         NOT NULL DEFAULT 1 COMMENT '1发放成功 2回滚 3待补偿',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_reward_key (reward_key),
  KEY idx_role_source (role_id, source_type),
  KEY idx_zone_created (zone_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='奖励流水与幂等日志';

CREATE TABLE IF NOT EXISTS role_scene_state (
  role_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  map_id              INT             NOT NULL DEFAULT 0,
  line_id             INT             NOT NULL DEFAULT 1,
  x                   INT             NOT NULL DEFAULT 0,
  y                   INT             NOT NULL DEFAULT 0,
  z                   INT             NOT NULL DEFAULT 0,
  dir_x               INT             NOT NULL DEFAULT 0,
  dir_y               INT             NOT NULL DEFAULT 0,
  dir_z               INT             NOT NULL DEFAULT 0,
  in_dungeon          TINYINT         NOT NULL DEFAULT 0,
  safe_area_left      TINYINT         NOT NULL DEFAULT 0,
  teleport_reason     INT             NOT NULL DEFAULT 0,
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (role_id),
  KEY idx_zone_map_line (zone_id, map_id, line_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色场景状态';

CREATE TABLE IF NOT EXISTS battle_record (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '战斗ID',
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL COMMENT '发起者',
  battle_type         VARCHAR(64)     NOT NULL COMMENT 'pve/pvp/daily/guild/... ',
  battle_sub_type     VARCHAR(64)     NOT NULL DEFAULT '',
  target_id           VARCHAR(128)    NOT NULL DEFAULT '',
  scene_id            INT             NOT NULL DEFAULT 0,
  lineup_payload      JSON            NOT NULL COMMENT '阵容快照',
  seed                BIGINT          NOT NULL DEFAULT 0,
  state               TINYINT         NOT NULL DEFAULT 1 COMMENT '1开始 2结束 3中断',
  start_at            DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  end_at              DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_role_type (role_id, battle_type),
  KEY idx_zone_state (zone_id, state),
  KEY idx_start_at (start_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='战斗主记录';

CREATE TABLE IF NOT EXISTS battle_settlement (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  battle_id           BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  win_flag            TINYINT         NOT NULL DEFAULT 0,
  star_count          INT             NOT NULL DEFAULT 0,
  score               BIGINT          NOT NULL DEFAULT 0,
  reward_payload      JSON            NULL COMMENT '结算奖励',
  report_uri          VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '对象存储地址',
  settlement_json     JSON            NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_battle_role (battle_id, role_id),
  KEY idx_zone_role (zone_id, role_id),
  KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='战斗结算';

CREATE TABLE IF NOT EXISTS rank_snapshot (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  zone_id             INT             NOT NULL,
  rank_type           VARCHAR(64)     NOT NULL COMMENT 'power/guild/activity/cross',
  sub_type            VARCHAR(64)     NOT NULL DEFAULT '',
  owner_id            BIGINT UNSIGNED NOT NULL COMMENT '角色或公会ID',
  score               BIGINT          NOT NULL DEFAULT 0,
  rank_no             INT             NOT NULL DEFAULT 0,
  snapshot_at         DATETIME(3)     NOT NULL,
  ext_json            JSON            NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_rank_owner_snapshot (zone_id, rank_type, sub_type, owner_id, snapshot_at),
  KEY idx_rank_query (zone_id, rank_type, sub_type, snapshot_at, rank_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='排行榜快照';

-- =========================================================
-- 3. 社交库：game_social_1001
-- =========================================================

CREATE TABLE IF NOT EXISTS guild (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '公会ID',
  zone_id             INT             NOT NULL,
  name                VARCHAR(64)     NOT NULL,
  badge_id            INT             NOT NULL DEFAULT 0,
  level               INT             NOT NULL DEFAULT 1,
  fund                BIGINT          NOT NULL DEFAULT 0,
  activation          BIGINT          NOT NULL DEFAULT 0,
  week_activation     BIGINT          NOT NULL DEFAULT 0,
  president_role_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
  president_name      VARCHAR(64)     NOT NULL DEFAULT '',
  min_level           INT             NOT NULL DEFAULT 1,
  min_score           BIGINT          NOT NULL DEFAULT 0,
  member_count        INT             NOT NULL DEFAULT 0,
  notice              VARCHAR(1024)   NOT NULL DEFAULT '',
  declaration         VARCHAR(1024)   NOT NULL DEFAULT '',
  president_declare   VARCHAR(1024)   NOT NULL DEFAULT '',
  status              TINYINT         NOT NULL DEFAULT 1,
  forbid_enter_until  DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_zone_name (zone_id, name),
  KEY idx_zone_level (zone_id, level),
  KEY idx_president_role_id (president_role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公会主表';

CREATE TABLE IF NOT EXISTS guild_member (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  guild_id            BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  role_name           VARCHAR(64)     NOT NULL DEFAULT '',
  post_code           INT             NOT NULL DEFAULT 0 COMMENT '职位编码',
  level               INT             NOT NULL DEFAULT 1,
  contribution        BIGINT          NOT NULL DEFAULT 0,
  week_contribution   BIGINT          NOT NULL DEFAULT 0,
  activation          BIGINT          NOT NULL DEFAULT 0,
  fight_power         BIGINT          NOT NULL DEFAULT 0,
  join_at             DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  last_active_at      DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_guild_role (guild_id, role_id),
  KEY idx_zone_role (zone_id, role_id),
  KEY idx_guild_post (guild_id, post_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公会成员';

CREATE TABLE IF NOT EXISTS guild_apply (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  guild_id            BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  role_name           VARCHAR(64)     NOT NULL DEFAULT '',
  level               INT             NOT NULL DEFAULT 1,
  score               BIGINT          NOT NULL DEFAULT 0,
  status              TINYINT         NOT NULL DEFAULT 1 COMMENT '1待处理 2通过 3拒绝 4撤销',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_guild_role_status (guild_id, role_id, status),
  KEY idx_role_id (role_id),
  KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公会申请';

CREATE TABLE IF NOT EXISTS guild_log (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  guild_id            BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  log_type            VARCHAR(64)     NOT NULL,
  operator_role_id    BIGINT UNSIGNED NOT NULL DEFAULT 0,
  target_role_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
  content_json        JSON            NOT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_guild_created (guild_id, created_at),
  KEY idx_log_type (log_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公会日志';

CREATE TABLE IF NOT EXISTS chat_message (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '消息ID',
  zone_id             INT             NOT NULL,
  channel_type        INT             NOT NULL COMMENT '世界/私聊/公会/队伍/城市',
  conversation_key    VARCHAR(128)    NOT NULL COMMENT '频道或会话键',
  sender_role_id      BIGINT UNSIGNED NOT NULL,
  sender_snapshot     JSON            NOT NULL COMMENT 'ChatPlayerBean 快照',
  target_role_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
  msg_type            TINYINT         NOT NULL DEFAULT 1 COMMENT '1文本 2语音 3分享 4系统',
  notice_id           INT             NOT NULL DEFAULT 0,
  text_content        VARCHAR(2048)   NOT NULL DEFAULT '',
  voice_duration      INT             NOT NULL DEFAULT 0,
  voice_url           VARCHAR(255)    NOT NULL DEFAULT '',
  share_payload       JSON            NULL COMMENT '分享卡牌/道具/阵容',
  ext_json            JSON            NULL,
  send_at             DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_conv_time (conversation_key, send_at),
  KEY idx_sender_time (sender_role_id, send_at),
  KEY idx_zone_channel_time (zone_id, channel_type, send_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='聊天消息';

CREATE TABLE IF NOT EXISTS mail_box (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '邮件ID',
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  mail_type           TINYINT         NOT NULL DEFAULT 1 COMMENT '1系统 2个人 3公会 4活动',
  title               VARCHAR(255)    NOT NULL DEFAULT '',
  content             TEXT            NOT NULL,
  global_ref_id       BIGINT UNSIGNED NOT NULL DEFAULT 0,
  reward_state        TINYINT         NOT NULL DEFAULT 0 COMMENT '0无附件 1可领取 2已领取',
  read_state          TINYINT         NOT NULL DEFAULT 0 COMMENT '0未读 1已读',
  delete_state        TINYINT         NOT NULL DEFAULT 0,
  sender_role_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
  expire_at           DATETIME(3)     NULL DEFAULT NULL,
  send_at             DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_role_mail (role_id, delete_state, send_at),
  KEY idx_zone_expire (zone_id, expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='邮件主表';

CREATE TABLE IF NOT EXISTS mail_attachment (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  mail_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  reward_payload      JSON            NOT NULL COMMENT '兼容 ItemMuseumBean',
  claim_key           VARCHAR(128)    NOT NULL COMMENT '领取幂等键',
  claim_state         TINYINT         NOT NULL DEFAULT 0 COMMENT '0未领 1已领 2回滚',
  claimed_at          DATETIME(3)     NULL DEFAULT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_claim_key (claim_key),
  UNIQUE KEY uk_mail_role (mail_id, role_id),
  KEY idx_role_state (role_id, claim_state)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='邮件附件';

CREATE TABLE IF NOT EXISTS team_room (
  id                  BIGINT UNSIGNED NOT NULL COMMENT '队伍ID',
  zone_id             INT             NOT NULL,
  target_type         INT             NOT NULL DEFAULT 0 COMMENT '副本/活动/跨服玩法',
  target_id           BIGINT UNSIGNED NOT NULL DEFAULT 0,
  captain_role_id     BIGINT UNSIGNED NOT NULL,
  min_level           INT             NOT NULL DEFAULT 1,
  max_member_count    INT             NOT NULL DEFAULT 3,
  auto_accept         TINYINT         NOT NULL DEFAULT 0,
  status              TINYINT         NOT NULL DEFAULT 1 COMMENT '1招募中 2进行中 3解散',
  ext_json            JSON            NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_zone_status (zone_id, status),
  KEY idx_captain_role_id (captain_role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='队伍房间';

CREATE TABLE IF NOT EXISTS team_member (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  team_id             BIGINT UNSIGNED NOT NULL,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  role_name           VARCHAR(64)     NOT NULL DEFAULT '',
  seat_no             INT             NOT NULL DEFAULT 1,
  join_state          TINYINT         NOT NULL DEFAULT 1 COMMENT '1在队 2暂离 3已退出',
  fight_power         BIGINT          NOT NULL DEFAULT 0,
  joined_at           DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_team_role (team_id, role_id),
  KEY idx_role_state (role_id, join_state)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='队伍成员';

-- =========================================================
-- 4. 活动库：game_activity_1001
-- =========================================================

CREATE TABLE IF NOT EXISTS activity_instance (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  zone_id             INT             NOT NULL,
  activity_code       VARCHAR(64)     NOT NULL COMMENT 'grandtournament/pvppeak/...',
  season_no           INT             NOT NULL DEFAULT 0,
  config_version      INT             NOT NULL DEFAULT 0,
  start_at            DATETIME(3)     NOT NULL,
  end_at              DATETIME(3)     NOT NULL,
  state               TINYINT         NOT NULL DEFAULT 1 COMMENT '1未开 2进行中 3结算 4关闭',
  runtime_json        JSON            NULL COMMENT '活动级运行态',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_zone_activity_season (zone_id, activity_code, season_no),
  KEY idx_zone_state_time (zone_id, state, start_at, end_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='活动实例';

CREATE TABLE IF NOT EXISTS role_activity_state (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  zone_id             INT             NOT NULL,
  activity_id         BIGINT UNSIGNED NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  progress_json       JSON            NOT NULL,
  score               BIGINT          NOT NULL DEFAULT 0,
  phase_no            INT             NOT NULL DEFAULT 0,
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_activity_role (activity_id, role_id),
  KEY idx_zone_role (zone_id, role_id),
  KEY idx_activity_score (activity_id, score)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色活动进度';

CREATE TABLE IF NOT EXISTS activity_reward_claim (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  zone_id             INT             NOT NULL,
  activity_id         BIGINT UNSIGNED NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  reward_code         VARCHAR(128)    NOT NULL,
  claim_key           VARCHAR(128)    NOT NULL,
  claim_state         TINYINT         NOT NULL DEFAULT 1 COMMENT '1成功 2回滚 3待补偿',
  reward_payload      JSON            NOT NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_claim_key (claim_key),
  UNIQUE KEY uk_activity_role_reward (activity_id, role_id, reward_code),
  KEY idx_zone_role (zone_id, role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='活动领奖幂等表';

-- =========================================================
-- 5. 运营库：game_ops
-- =========================================================

CREATE TABLE IF NOT EXISTS gm_operation_log (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  operator_account    VARCHAR(64)     NOT NULL,
  operator_name       VARCHAR(64)     NOT NULL DEFAULT '',
  zone_id             INT             NOT NULL DEFAULT 0,
  target_role_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
  operation_type      VARCHAR(64)     NOT NULL COMMENT 'ban/mail/reward/modify_currency',
  operation_payload   JSON            NOT NULL,
  ticket_no           VARCHAR(64)     NOT NULL DEFAULT '',
  client_ip           VARCHAR(64)     NOT NULL DEFAULT '',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_zone_target_time (zone_id, target_role_id, created_at),
  KEY idx_operator_time (operator_account, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='GM 操作审计';

CREATE TABLE IF NOT EXISTS compensation_job (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  zone_id             INT             NOT NULL,
  job_code            VARCHAR(64)     NOT NULL,
  title               VARCHAR(255)    NOT NULL DEFAULT '',
  reason              VARCHAR(255)    NOT NULL DEFAULT '',
  reward_payload      JSON            NOT NULL,
  target_selector     JSON            NOT NULL COMMENT '目标圈选条件',
  status              TINYINT         NOT NULL DEFAULT 1 COMMENT '1待执行 2执行中 3完成 4取消',
  created_by          VARCHAR(64)     NOT NULL DEFAULT '',
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_job_code (job_code),
  KEY idx_zone_status (zone_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='补偿任务';

CREATE TABLE IF NOT EXISTS payment_order (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  zone_id             INT             NOT NULL,
  role_id             BIGINT UNSIGNED NOT NULL,
  account_id          BIGINT UNSIGNED NOT NULL,
  channel_order_no    VARCHAR(128)    NOT NULL,
  product_id          VARCHAR(64)     NOT NULL,
  amount_cent         BIGINT          NOT NULL DEFAULT 0,
  currency_code       VARCHAR(16)     NOT NULL DEFAULT 'CNY',
  order_state         TINYINT         NOT NULL DEFAULT 1 COMMENT '1创建 2已支付 3已到账 4关闭',
  deliver_key         VARCHAR(128)    NOT NULL COMMENT '到账幂等键',
  paid_at             DATETIME(3)     NULL DEFAULT NULL,
  delivered_at        DATETIME(3)     NULL DEFAULT NULL,
  ext_json            JSON            NULL,
  created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_channel_order_no (channel_order_no),
  UNIQUE KEY uk_deliver_key (deliver_key),
  KEY idx_role_time (role_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='充值订单';

-- =========================================================
-- 6. 落地约束建议
-- =========================================================
-- 1. 角色相关写操作一律经 Player Actor 串行，禁止多服务并发直写 role_* 表。
-- 2. social 库内 guild/chat/mail/team 可按区服独立部署；跨服玩法不直连本表，走跨服聚合域。
-- 3. inventory_item.ext_json 必须由服务端按 museum_type 做 schema 校验，避免脏数据扩散。
-- 4. mail_attachment、role_reward_log、activity_reward_claim、payment_order 使用幂等键防重复发奖。
-- 5. battle_record/report_uri 指向对象存储，长回放不要全塞 MySQL。
