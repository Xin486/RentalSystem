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
