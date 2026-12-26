# 赛事聚合后端

## 启动 PostgreSQL

```powershell
docker compose up -d postgres
```

数据库容器首次创建时会执行 `data/migrations/000001_init.sql`。后端每次启动都会执行迁移 runner，补齐 `data/migrations` 下尚未完成的版本。迁移版本记录在 PostgreSQL 的 `schema_migrations` 表中，启动过程使用事务和 advisory lock，重复启动会自动跳过已完成的版本，因此已有数据卷不需要删除或手动执行新增迁移。

## 配置 TokenDance 和 Claude Agent SDK

项目使用 Node.js 版 Claude Agent SDK 作为调研 Agent runtime。Go worker 通过 `infra/agent` 启动 `agent/run.mjs`，Agent SDK 使用 Anthropic Messages 协议访问 TokenDance 网关。

在 `.env` 中填写：

```dotenv
TOKENDANCE_BASE_URL=https://tokendance.space/gateway
TOKENDANCE_API_KEY=填入你的 TokenDance API Key
TOKENDANCE_MODEL=deepseek-v4.1-flash-1017
AGENT_SCRIPT=agent/run.mjs
AGENT_MAX_TURNS=8
```

`TOKENDANCE_API_KEY` 通过 `ANTHROPIC_API_KEY` 传给 Claude Agent SDK，使用 TokenDance Anthropic Messages 接口的 `x-api-key` 鉴权。项目不会把 API Key 写入 Go 日志或任务记录。

## 启动 Go 服务

```powershell
go run ./cmd/competition-aggregation
```

服务会自动读取项目根目录的 `.env`。也可以使用系统环境变量覆盖 `.env` 中的同名配置。

当前提供赛事查询、调研任务状态和每日调研启动接口。每日调研任务会通过 Claude Agent SDK 调用 DeepSeek `deepseek-v4.1-flash-1017`，Agent 返回 JSON 后由 Go 后端完成校验、标准化、去重和入库。

