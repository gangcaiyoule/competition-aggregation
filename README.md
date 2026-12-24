# 赛事聚合后端

## 启动 PostgreSQL

```powershell
docker compose up -d postgres
```

数据库容器首次创建时会自动执行 `data/migrations/000001_init.sql`。如果已经创建过数据卷，修改迁移文件不会自动重新执行，需要手动执行迁移或删除本地数据卷。

## 启动 Go 服务

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:55432/competition_aggregation?sslmode=disable"
$env:INTERNAL_TOKEN = "change-me"
$env:HTTP_ADDR = ":8080"
go run ./cmd/competition-aggregation
```

当前版本已经提供赛事查询和调研任务状态接口。Claude Agent runner 仍是占位实现，调用每日调研接口后会将任务标记为失败，并记录 `research runner is not configured`。后续接入 Agent 时实现 `infra/agent.Runner` 即可。

