# RentalSystem 2.0 | 算力租赁管理平台

本版将 Python 后端重写为 Go。三块可独立运行：Vue 3 / Vite 8 前端、Go 核心 API、Go 只读报表服务。正式部署使用 PostgreSQL，SQLite 仅用于本地演示或迁移源。保留原有机型筛选与对比、按月报价、库存、申请、人工审批、到期提醒和续租流程。可以从管理员看板下载聚合 CSV。

## 工单时间线

客户在「我的节点记录」打开「查看工单时间线」，可按时间查看申请、交付、拒绝或撤回、续租和结单。管理员可以在「工单审批」或「续租审批」查看同一工单的时间线及处理账号。客户只能看自己的工单；时间线不显示联系人、交付说明和续租备注。旧工单缺少审计记录时，仅展示原库已记录日期的节点，不补造操作人。此功能不改订单、租期或库存，也不需要数据库迁移。

## 界面语言与导出

在网页顶部切换「简体中文」或「English」，同一浏览器刷新后保留选择。登录、客户及管理界面、通知、工单时间线和打印报价单使用此设置。目录名称、备注和自定义门户文案按原文展示。

管理员在「工单审批」按状态、到期窗口和申请日期筛选，再点「导出筛选工单 CSV」。申请日期按北京时间，文件中的时间列为 UTC。导出含所有符合筛选的页面，每次最多 5000 条，字段不包含申请人、联系方式、用途和交付信息。超过上限请缩小范围。

## 站内通知

客户登录后从页面顶部的「通知」查看节点交付、原申请拒绝和续租决定，可打开对应工单时间线并逐条标为已读。只显示自己的工单，最近 30 天最多 50 条，不包含交付信息、内部备注或处理账号。通知在登录或打开通知面板时刷新，不发送邮件或外部消息。

## A4 报价单

在「我的节点记录」或管理员「工单审批」点「查看报价单」，即可打印或在浏览器中选「另存为 PDF」。报价使用原申请工单留存的机型名称、月租、租期和总价；目录调价或下架也不会更改它。新工单同时快照申请时的 GPU（如有）、卡数、单卡显存、CPU、内存、存储、网络和机房地区。目录修改或下架不影响先前工单的规格。未保存规格的旧工单继续按原报价显示，明确提示缺少历史配置，不从现行目录补填。报价不包含续租、不收款、不更改工单或库存。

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

原生部署首次启动必须显式提供可读的旧库快照。已部署实例缺少 PostgreSQL 数据时，启动器会拒绝初始化空库。先确认原运行目录和挂载，再从已验证备份恢复；不要删除部署标记绕过检查。

## 原生 PostgreSQL 停机备份

仅适用于 `deploy/cloud-native.sh` 原生部署，不适用于正在运行的数据库或 Docker Compose 卷。维护窗口内先正常停止服务，然后运行：

```bash
RENTAL_NATIVE_ROOT=/path/to/runtime bash deploy/cloud-backup.sh
```

脚本持有启动锁，确认数据库停止后才复制。输出为运行目录 `backups/` 下的独立目录，含 `pgdata.tar.gz` 和 `SHA256SUMS`。备份含业务数据，按敏感数据保存，勿提交 Git 或公开分享。运行目录的凭据配置不在包内，应由负责人单独安全保管。带外置表空间或 WAL 符号链接的数据库会被拒绝。

默认路径与数据库共用运行目录。要防止运行盘、临时工作区或整个实例丢失时备份一起消失，先挂载独立持久存储，确认 `findmnt --target /mnt/rental-backup` 指向预期卷，在上面由运行用户准备权限为 `0700` 的专用子目录，再执行：

```bash
RENTAL_NATIVE_ROOT=/path/to/runtime RENTAL_BACKUP_DIR=/mnt/rental-backup/private bash deploy/cloud-backup.sh
```

目的地必须是运行目录外已存在的绝对路径，不接受符号链接；配置无效会直接报错，不会回退到本地。对于依赖挂载的定时备份，建议额外开启严格检查：

```bash
RENTAL_NATIVE_ROOT=/path/to/runtime \
RENTAL_BACKUP_DIR=/mnt/rental-backup/private \
RENTAL_BACKUP_MOUNT=/mnt/rental-backup \
RENTAL_BACKUP_SOURCE='nas.example:/rental-backup' \
bash deploy/cloud-backup.sh
```

将示例中的源替换为已核实的 `findmnt -n -o SOURCE -T /mnt/rental-backup/private` 输出。严格模式拒绝缺失的挂载、错误的源或被子挂载覆盖的目录；只设置两个严格参数中的一个也会报错。未开启时仍兼容原来的备份路径配置。脚本不会创建挂载点，核对挂载也不能证明存储能独立保留；首次使用前应从该目的地做一次隔离恢复。

恢复演练先在备份目录运行 `sha256sum -c SHA256SUMS`，再解包到独立空目录。使用兼容的 PostgreSQL 版本、独立端口和授权的凭据启动副本，验证 API 和只读报表。不要直接覆盖现有数据目录。脚本不会关闭服务、初始化数据库或自动执行恢复。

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
