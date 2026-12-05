# RentalSystem 2.0 | 算力租赁管理平台

本版将 Python 后端重写为 Go。三块可独立运行：Vue 3 / Vite 8 前端、Go 核心 API、Go 只读报表服务。正式部署使用 PostgreSQL，SQLite 仅用于本地演示或迁移源。保留原有机型筛选与对比、按月报价、库存、申请、人工审批、到期提醒和续租流程。可以从管理员看板下载聚合 CSV。

## 工单时间线

客户在「我的节点记录」打开「查看工单时间线」，可按时间查看申请、交付、拒绝或撤回、续租和结单。管理员可以在「工单审批」或「续租审批」查看同一工单的时间线及处理账号。客户只能看自己的工单；时间线不显示联系人、交付说明和续租备注。旧工单缺少审计记录时，仅展示原库已记录日期的节点，不补造操作人。此功能不改订单、租期或库存，也不需要数据库迁移。

## 部署

### Docker Compose

安装 Docker 与 Compose v2，复制配置模板，分别生成数据库口令、内部服务 Token、初始管理员口令（每个用不同随机值，例如 `openssl rand -hex 24`）。数据库口令若带特殊字符，在 URL 中需要按 URL 规则编码。

```bash
cp .env.example .env
chmod 600 .env
# 编辑 .env，填好所有必填值，保持数据库、API、报表不对外发布。
docker compose up -d --build
curl -fsS http://127.0.0.1:8080/api/health
```

仅在本机开放前端：`http://127.0.0.1:8080`。API 与前端物理分开部署，通过边缘反向代理保持浏览器同源；不需要跨域通配权限。正式对外使用必须配置 TLS 和访问控制。新安装的管理员用户名为 admin，使用自己设置的初始密码；首次初始化后清除引导变量并重建 API。服务端不内置密码。

### 不装 Docker 的本地演示

准备 Go（建议近期仍获得安全更新的稳定版本）、C 编译器（演示 SQLite 驱动需要）、Node.js 24、npm、OpenSSL：

```bash
read -r -s -p '初始管理员密码，至少 10 位：' RENTAL_ADMIN_PASSWORD; echo
export RENTAL_ADMIN_PASSWORD
./start-local.sh
```

演示默认用 SQLite，只面向本机。不要用它评估生产并发。云电脑已有通过真实 PostgreSQL 验证的原生启动方式，参见 `deploy/cloud-native.sh`。

## 从 1.3 迁移

1. 停止旧版本写入，确认备份是一致的 SQLite 快照；保留原库与旧运行文件。
2. 新建空 PostgreSQL 数据库。暂不设置 API 的初始管理员口令，避免生成额外账户。
3. 将 `RENTAL_DATABASE_URL` 指向目标，用 Go 迁移工具导入：

```bash
(cd goapp && go run ./cmd/migrate --sqlite-backup /absolute/path/backup.sqlite3)
```

工具只读源库，在一个事务内导入并核对各表行数，不覆盖有业务数据的目标。账号密码哈希原样保留，旧登录会话不迁移，需要重新登录。迁移验证通过后再启动新前端、API 和报表。云端保留了旧 SQLite 成为回退点；新库开始写入后，直接回退到旧库会遗漏新增数据，不能盲目切换。

## 多用户设计

- Go API 有连接池；各实例共享 PostgreSQL 会话与状态。和库存有关的写入在事务中锁定相应的设备或订单，不依赖单个 Go 进程的内存锁来保证分配正确。
- 报表使用只读事务，不接管下单与审批。生产建议单独设置 `RENTAL_REPORT_DATABASE_URL`，仅给该账号连接数据库、访问 schema、读取 `applications` / `renewals` 的权限。原生云端启动默认采用单独只读账号。未设置时 Compose 复用数据库连接身份，但报表查询仍在只读事务内。配置内部 Token；不要对外暴露报表端口。
- 当前仍是一套 PostgreSQL、两个 Go 服务：核心业务一起事务提交，报表单独部署，**不是**把每个业务模块拆成独立数据库的完整分布式系统。API 可多实例，但容量、故障转移、资源上限和外部负载均衡仍需按实际部署验证。
- 只在 API 不对外暴露、入口会覆盖 `X-Rental-Client-IP` 时启用 `RENTAL_TRUST_EDGE=1`。在线上入口做独立限流和 TLS；线上 PostgreSQL 必须有持久卷、定期备份、恢复演练和保留策略。

验证结果见 [TESTING.md](TESTING.md)。
