# dldl

`dldl` 是基于现有客户端、Frida dump、协议整理文档和外部资源反推后开始重建的服务端工程仓库。

当前目标不是一次性“写完 95% 功能”，而是按工程级规范，把这个仓库建设成能够持续推进到该目标的可执行项目：

- 有清晰的 Monorepo 结构
- 有可维护的 `proto` 契约
- 有消息路由与代码生成入口
- 有网关与核心服务的骨架代码
- 有数据库迁移与设计文档
- 有可持续迭代的 roadmap

## 当前范围

首批重点覆盖：

- 登录与协议更新
- 玩家主状态
- 地图与场景
- 战斗
- 公会/聊天/邮件/队伍
- 奖励模型与物品博物馆模型

## 仓库结构

```text
cmd/                    服务入口
internal/               核心业务代码
proto/                  proto 定义
docs/                   架构、参考资料、路线图
migrations/             数据库迁移
scripts/                生成脚本、同步脚本
deployments/            本地与部署配置
testdata/               协议与 dump 样本
```

## 构建说明

本机当前未安装 `go/protoc`，所以仓库默认提供“声明式工具链”：

- `Makefile`
- `buf.yaml`
- `buf.gen.yaml`
- Python 生成脚本

装好 Go、Buf 后可以执行：

```powershell
make proto
make gen-routes
make build
```

## 当前状态

当前仓库已经具备：

- 第一版服务端技术方案
- 数据库表结构初稿
- 服务接口与消息路由设计
- 结构化 `proto` 契约初稿
- 网关路由骨架
- 奖励模型设计

下一步会持续补齐：

- 更完整的 proto 字段
- pb 与业务模型转换器
- 真正可运行的 gateway
- player/scene/battle/social 的最小可运行实现

## 参考来源

关键参考已同步到仓库：

- `docs/architecture/`
- `docs/reference/`
- `testdata/dumps/`
- `testdata/protocol/`
- `testdata/client/`
