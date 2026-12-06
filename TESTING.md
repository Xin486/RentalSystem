# RentalSystem 2.0 验收

- Go 测试：SQLite、真实 PostgreSQL 18.7、SQLite 到 PostgreSQL 迁移、月末日期。
- PostgreSQL 回归由两个独立连接池同时审批同一台最后库存，准确得到一成功、一冲突。另用 12 并发发起 120 个目录读取请求，全部成功；本地一次运行 P95 约 23 ms。这是小规模冒烟测试，不是容量压测。
- 迁移测试验证原账号密码仍可登录、旧会话失效、提交记录保留且不会重复覆盖目标。
- Chromium 经独立前端入口、核心 Go API、报表服务和真实 PostgreSQL 走通注册、选型、申请、审批、续租、结单和 CSV 下载。
- Vue / Vite 8 构建、JavaScript 筛选单测通过。没有使用 Python API 提供上述功能。
- 云电脑已用 Linux 原生服务验证。Compose 配置随包交付；当前云电脑没有 Docker，未把 Compose 实机运行当作验证结果。

本地回归（PostgreSQL 工具 `initdb`/`pg_ctl` 在 PATH；安装 Playwright 并准备 Chromium；测试只创建临时库）：

```bash
npm --prefix frontend ci
npm --prefix frontend run build
node --test frontend/tests/*.test.mjs
npm --prefix frontend install --no-save --package-lock=false playwright
(cd frontend && npx playwright install chromium)
tests/postgres-browser.sh
```

## 2026-12-04 功能回归补测

基线：Go 2.0，使用独立临时 SQLite 与 PostgreSQL 18.7，并从独立前端入口跑真实 API 的 Chromium 流程。未在运行实例写测试账号或工单。

| 模块 | 已验证 |
| --- | --- |
| 登录和账号 | 注册、用户名不区分大小写、重名、错密码、改密、旧会话失效、退出 |
| 隔离与权限 | 未登录 401、普通用户访问管理接口 403、其他客户无法读取或撤回工单 |
| 机型与平台 | 搜索筛选、对比、报价、发布与编辑、上下架、已交付时不能下调到不足的总库存、平台设置 |
| 工单与续租 | 表单校验、审批和拒绝、撤回、操作记录、分页、续租报价检查、重复续租、结单先处理待审续租 |
| 到期与库存 | 按日历月计算、已到期筛选、到期不自动释放、并发审批最后一台时仅分配一次 |
| 报表与迁移 | 报表正常时可下载 CSV；报表不可用时管理看板可继续，CSV 明确返回不可用；迁移使用临时库，保留账号和订单，不迁移旧会话 |

结果：新增 6 类回归分别在两种数据库跑通，加上已有 4 个 Go 用例，共 16 个功能/集成检查；前端 2 项单测及 Chromium 流程通过。另用 12 并发发起 120 个目录读取请求，全部成功。本次不是容量压测。

未覆盖：Windows 实机、Docker Compose 实机、生产高可用与长时间压力、真实备份恢复演练。在线支付、计费扣款、自动开机和邮件提醒不在此版本实现内。

### 界面重构验收

使用全新临时 PostgreSQL 和 Chromium 从登录走到结单。检查桌面机型并排、320/390/768px 市场页面不横向溢出、手机申请窗、键盘焦点、分项报价和正确租期。筛选、排序、比对、详情、申请、交付、续租、回收和 CSV 通过，Go 功能回归与前端单测同时通过。没有修改真实订单或库存。

### 统一工单时间线验收

- 临时 SQLite 与 PostgreSQL：验证工单归属、未登录与管理权限、申请/交付/拒绝、续租三种处理结果、结单、分页、同秒事件排序，以及缺少旧审计记录时的日期回退。确认不显示交付说明、联系方式和续租备注，客户看不到处理账号。
- Chromium 连真实临时 PostgreSQL：验证管理员与客户视图、手机工单弹窗、续租生效和结单后历史保留。原有选机、申请、库存回收与 CSV 流程回归通过。

### A4 报价单验收

Chromium 与隔离 PostgreSQL 验证：管理端改目录月价后，客户与管理员看到的原报价仍为锁定月租 ¥3,200.50、两个月合计 ¥6,401.00。另一个客户页面不出现该报价；点击打印没有发出请求，工单维持已结单。390 px 宽页面无溢出。

设置 `RENTAL_PREVIEW_DIR` 运行 `tests/postgres-browser.sh`，会生成测试用 `RentalSystem-A4-Quote.pdf`。用 `pdfinfo` 确认单页 A4（约 595 × 842 pt），用 `pdftotext` 检查中文标题和锁定总价；不打印操作按钮、导航或联系方式。
