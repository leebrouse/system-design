# 短链工作台

本地优先的短链接系统，完整实现注册登录、短链生命周期、Redis cache-aside、Kafka 异步点击分析、PostgreSQL 事实源和 React 工作台。

## 快速启动

```bash
docker compose up --build -d
```

启动完成后：

- 工作台：<http://localhost:3000>
- API 与公开短链：<http://localhost:8080>
- PostgreSQL：`localhost:5432`
- Redis：`localhost:6379`
- Kafka（宿主机开发）：`localhost:29092`

首次进入工作台直接注册账户。链接创建后会展示形如 `http://localhost:8080/<code>` 的公开地址。

```bash
docker compose logs -f api worker frontend
docker compose down
```

## 架构

```text
React SPA -> Nginx /api proxy -> Gin API
                                  |-- PostgreSQL (source of truth)
                                  |-- Redis (cache, rate limit, session)
                                  `-- bounded queue -> Kafka link-clicks

Kafka link-clicks -> consumer -> PostgreSQL click_events
                             `-> PostgreSQL click_aggregates

GET /<code> -> Redis -> PostgreSQL fallback -> 302 Location
```

- 创建和访问走同步路径；点击事件异步发布，不阻塞重定向。
- `code` 由数据库唯一约束裁决，8 位随机 Base62，支持 4-16 位自定义别名。
- 短码和别名软删除后不再复用。
- 可修改链接返回 `302` 与 `Cache-Control: no-store, private`。
- Kafka 使用至少一次投递，`event_id` 唯一约束保证重复事件只累计一次。
- 处理失败的消息进入 `link-clicks-dlq`。

## 本地开发

先启动依赖：

```bash
docker compose up -d db redis kafka kafka-init
```

后端：

```bash
cd backend
go run ./cmd/api
```

另开终端启动 consumer：

```bash
cd backend
go run ./cmd/worker
```

前端：

```bash
cd frontend
npm install
npm run dev
```

开发前端地址为 <http://localhost:5173>，Vite 将 `/api` 代理到 `localhost:8080`。

## 配置

常用环境变量见 [`.env.example`](.env.example)。

| 变量 | 用途 | 本地默认 |
| --- | --- | --- |
| `PUBLIC_BASE_URL` | 短链公开基址 | `http://localhost:8080` |
| `REGISTRATION_ENABLED` | 是否开放注册 | `true` |
| `ALLOW_PRIVATE_URLS` | 是否允许 localhost/私网目标 | 仅本地 `true` |
| `COOKIE_SECURE` | Cookie 是否只走 HTTPS | 本地 `false` |
| `KAFKA_BROKERS` | Kafka broker | `localhost:29092` 或容器内 `kafka:9092` |
| `LINK_CACHE_TTL` | 正缓存基础 TTL | `5m` |
| `NEGATIVE_CACHE_TTL` | 未知短码负缓存 | `30s` |

生产环境必须设置独立且随机的 `IP_HASH_SALT`，启用 `COOKIE_SECURE`，并按部署域名收紧 `ALLOWED_ORIGINS`。

## 管理员

首版不提供管理员后台，通过命令行创建或提升管理员：

```bash
cd backend
go run ./cmd/create-admin \
  -email admin@example.com \
  -name Administrator \
  -password 'replace-with-a-strong-password'
```

容器内执行：

```bash
docker compose exec api /app/create-admin \
  -email admin@example.com \
  -name Administrator \
  -password 'replace-with-a-strong-password'
```

## API

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `POST` | `/api/v1/auth/register` | 注册 |
| `POST` | `/api/v1/auth/login` | 登录并设置会话 Cookie |
| `POST` | `/api/v1/auth/logout` | 退出 |
| `GET` | `/api/v1/auth/me` | 当前用户 |
| `GET` | `/api/v1/dashboard` | 账户概览 |
| `POST` | `/api/v1/links` | 创建短链 |
| `GET` | `/api/v1/links` | 搜索、筛选、分页 |
| `GET` | `/api/v1/links/:code` | 链接详情 |
| `PATCH` | `/api/v1/links/:code` | 修改目标、有效期或启停 |
| `DELETE` | `/api/v1/links/:code` | 软删除 |
| `GET` | `/api/v1/links/:code/stats` | 按日点击趋势 |
| `GET` | `/:code` | 公开 302 跳转 |

写请求会校验 `Origin`；认证使用 HttpOnly Session Cookie，会话保存在 Redis。

## 测试

```bash
make test
```

真实 PostgreSQL/Redis 集成测试：

```bash
docker compose up -d db redis
make test-integration
```

构建并运行完整系统后执行浏览器主链路：

```bash
docker compose up --build -d
cd frontend
npx playwright install chromium
npm run e2e
```

端到端测试覆盖注册、登录、创建短链、公开 302、Kafka 消费和详情统计。
