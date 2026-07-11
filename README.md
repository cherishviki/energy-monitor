# 能源化工企业能耗监测与优化系统

能源化工企业能耗监测与优化系统，实现水、电、气等能源数据的实时采集、多维度统计分析、AI 驱动的异常识别与优化建议，以及自动化的报告生成能力。系统采用 Go + React + PostgreSQL 技术栈，通过 Docker 容器化部署，包含数据模拟器用于演示和开发环境。

---

## 1. 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                      前端 (React + Vite)                        │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────┐  │
│  │  看板页   │ │ 分析页    │ │ 告警页    │ │ 系统设置页        │  │
│  │  ECharts  │ │ 多维/趋势 │ │ 规则/列表 │ │ 用户/产线/KPI    │  │
│  └──────────┘ └──────────┘ └──────────┘ └──────────────────┘  │
│                         Axios + Zustand                         │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTP / WS
┌──────────────────────────▼──────────────────────────────────────┐
│                    后端 (Go + Gin)                              │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────┐  │
│  │ 认证模块  │ │ 业务服务  │ │ 数据模拟器│ │  AI 分析引擎      │  │
│  │ JWT/Bcrypt│ │ 7个Service│ │ 30s周期  │ │  异常检测/建议    │  │
│  └──────────┘ └──────────┘ └──────────┘ └──────────────────┘  │
│                      Middleware (JWT/CORS/日志)                  │
└──────┬──────────────┬──────────────┬────────────────────────────┘
       │              │              │
┌──────▼──────┐ ┌─────▼──────┐ ┌────▼──────┐
│ PostgreSQL  │ │   Redis    │ │  TDengine │
│ 业务数据存储 │ │ 缓存/消息  │ │ 时序数据   │
└─────────────┘ └────────────┘ └───────────┘
```

---

## 2. 技术栈

| 层级 | 技术选型 | 版本 | 用途 |
|------|---------|------|------|
| 前端框架 | React + TypeScript | 18.x + 5.5+ | SPA 单页应用 |
| 构建工具 | Vite | 5.x | 开发服务器与构建 |
| 可视化 | ECharts 5 | 5.5+ | 能耗图表、仪表盘 |
| 状态管理 | Zustand | 4.x | 全局状态管理 |
| HTTP 客户端 | Axios | 1.x | API 请求 |
| 后端框架 | Go (Gin) | 1.22+ | RESTful API |
| 数据库 | PostgreSQL | 15+ | 业务数据 |
| 时序数据库 | TDengine | 3.x | 高频能耗数据（预留） |
| 缓存 | Redis | 7+ | 缓存、消息队列 |
| 容器化 | Docker + Compose | - | 环境编排 |
| 图标 | lucide-react | - | UI 图标 |
| 字体 | Inter / JetBrains Mono | - | UI 排版 |

---

## 3. 功能特性

### 3.1 认证与用户管理

| 功能 | 说明 |
|------|------|
| 登录 | JWT 双 Token（Access 2h + Refresh 7d），支持密码显隐 |
| 账号申请 | 公开注册入口，提交后管理员审批 |
| 审批流程 | 管理员通过/拒绝申请，通过时自动生成随机密码 |
| 角色权限 | 四级 RBAC：admin / manager / operator / viewer |
| 用户 CRUD | 管理员可创建、删除用户 |

### 3.2 能耗看板

| 功能 | 说明 |
|------|------|
| 总览统计 | 总能耗、设备数、告警数、能源类型数的统计卡片 |
| 能耗分布 | ECharts 饼图展示各能源类型消耗占比 |
| 能耗对比 | ECharts 柱状图展示各类型能耗数值 |
| 实时更新 | 每 30 秒自动轮询刷新数据 |
| 近期告警 | 面板展示最新告警列表，支持确认/解除操作 |

### 3.3 多维分析

| 功能 | 说明 |
|------|------|
| 时间范围选择 | 支持自定义日期范围查询 |
| 产线对比 | 各产线能耗柱状对比图 |
| 能源类型筛选 | 按能源类型过滤分析数据 |

### 3.4 趋势分析

| 功能 | 说明 |
|------|------|
| 历史趋势 | 24 小时内按小时聚合的能耗趋势折线图 |
| 实时模拟 | 数据模拟器提供 7 天历史数据 |

### 3.5 告警管理

| 功能 | 说明 |
|------|------|
| 告警列表 | 分页展示所有告警记录，含时间/消息/值/级别/状态 |
| 告警操作 | 确认告警、解除告警 |
| 告警规则 | 创建/查看告警规则，配置阈值、条件、严重级、冷却时间 |
| 种子数据 | 20 条近 7 天历史告警（覆盖 5 种能源类型） |

### 3.6 设备管理

| 功能 | 说明 |
|------|------|
| 设备列表 | 分页展示设备名称、编码、协议、状态、采集间隔 |
| 设备配置 | 创建设备配置（名称、编码、能源类型、产线、协议参数） |
| 种子数据 | 8 个设备，覆盖 4 条产线和 5 种能源类型 |

### 3.7 产线班组管理

| 功能 | 说明 |
|------|------|
| 产线管理 | 新增/查看产线（名称、编码、区域） |
| 班组管理 | 新增/查看班组（名称、编码、轮班方式） |
| 绑定关系 | 产线与班组的多对多绑定 |

### 3.8 KPI 管理

| 功能 | 说明 |
|------|------|
| KPI 目标 | 按产线、能源类型设定月度能耗目标 |
| 实际值追踪 | 自动生成实际消耗值，对比目标值 |
| 种子数据 | 20 条 KPI 数据（7 月和 8 月目标） |

### 3.9 AI 智能分析

| 功能 | 说明 |
|------|------|
| 异常检测 | 实时对比当前值与历史均值，检测异常峰值和趋势预警 |
| 节能建议 | 8 条模板化建议按高/中/低优先级排序 |
| 产线能效评分 | 每条产线的 A-E 等级评分与可视化进度条 |
| 未来 24h 预测 | 基于峰谷平模型生成 24 小时能耗预测 |

### 3.10 告警模板（数据模拟器）

| 功能 | 说明 |
|------|------|
| 后台运行 | 每 30 秒自动生成一轮模拟数据 |
| 峰谷模型 | 早高峰 8-12h(+30%)、下午 13-17h(+20%)、夜间 23-6h(-60%) |
| 随机噪声 | 每次 ±6% 随机波动 |
| 异常触发 | 5% 概率产生异常峰值并生成告警 |
| 历史回填 | 启动时生成 7 天历史数据 |

---

## 4. 用户角色与权限

| 功能模块 | admin | manager | operator | viewer |
|----------|:-----:|:-------:|:--------:|:------:|
| 能耗看板 | ✓ | ✓ | ✓ | ✓ |
| 多维/趋势分析 | ✓ | ✓ | ✓ | ✗ |
| 告警管理 | ✓ | ✓ | ✓ | ✗ |
| 告警规则 | ✓ | ✓ | ✗ | ✗ |
| 报告管理 | ✓ | ✓ | ✓ | ✓ |
| 设备管理 | ✓ | ✓ | ✓ | ✗ |
| **用户管理（申请审批）** | ✓ | ✗ | ✗ | ✗ |
| 产线班组 | ✓ | ✓ | ✗ | ✗ |
| KPI 管理 | ✓ | ✓ | ✗ | ✗ |
| AI 智能分析 | ✓ | ✓ | ✗ | ✗ |

### 默认账号

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin | admin123 | 系统管理员 |
| manager | manager123 | 运营管理员 |
| operator | operator123 | 操作员 |
| viewer | viewer123 | 观察员 |

---

## 5. 账号申请与审批流程

```
用户端                          管理员端
  │                               │
  ├─ 登录页 → "申请账号"           │
  │  ├─ 填写用户名/姓名/电话/邮箱   │
  │  └─ 提交申请                   │
  │       │                       │
  │       ▼                       │
  │  申请已提交                     │
  │  等待管理员审批                 │
  │                               │
  │                      ┌────────▼────────┐
  │                      │ 用户管理 → 申请审批│
  │                      │ 显示待审批申请     │
  │                      └────────┬────────┘
  │                               │
  │            ┌──────────────────┼──────────────────┐
  │            ▼                  ▼                   ▼
  │       通过(自动)           拒绝(填写原因)
  │            │                  │
  │            ▼                  ▼
  │     生成随机密码          显示拒绝原因
  │     管理员告知用户
  │       │
  │       ▼
  │  用户可用密码登录
```

---

## 6. 数据库设计

### 6.1 表清单

| 表名 | 说明 | 核心字段 |
|------|------|---------|
| `users` | 用户表 | id, username, password_hash, role_id, status |
| `roles` | 角色表 | id, role_name, description, permissions |
| `production_lines` | 产线表 | id, line_name, line_code, area, status |
| `teams` | 班组表 | id, team_name, team_code, leader_id, shift_type |
| `line_team_bind` | 产线班组关联 | line_id, team_id, effective_date |
| `devices` | 设备表 | id, device_name, device_code, energy_type_id, line_id, protocol_type, status |
| `energy_types` | 能源类型表 | id, type_code, type_name, unit, price_per_unit |
| `alert_rules` | 告警规则表 | id, rule_name, device_id, alert_type, condition(jsonb), threshold_value, severity |
| `alerts` | 告警记录表 | id, rule_id, device_id, alert_time, actual_value, threshold_value, status, severity, message |
| `kpi_targets` | KPI 目标表 | id, line_id, team_id, energy_type_id, target_period, target_value, actual_value, unit |
| `reports` | 报告表 | id, report_name, report_type, period_start, period_end, file_path, status |
| `manual_data_entries` | 手动录入/模拟数据 | id, device_id, energy_type_id, reading_time, value, entered_by |
| `account_applications` | 账号申请表 | id, username, real_name, phone, email, status, processed_by, processed_at, remark |

### 6.2 ER 关系

```
users ──→ roles (role_id)
users ──→ alerts (confirmed_by / resolved_by)
users ──→ account_applications (processed_by)

production_lines ──→ devices (line_id)
production_lines ──→ line_team_bind (line_id)

teams ──→ line_team_bind (team_id)

energy_types ──→ devices (energy_type_id)
energy_types ──→ kpi_targets (energy_type_id)

devices ──→ alert_rules (device_id)
devices ──→ alerts (device_id)
devices ──→ manual_data_entries (device_id)

alert_rules ──→ alerts (rule_id)
```

---

## 7. API 接口文档

### 7.1 认证模块

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| POST | `/api/v1/auth/login` | 公开 | 登录，返回 JWT Token |
| POST | `/api/v1/auth/apply` | 公开 | 提交账号申请 |
| GET | `/api/v1/auth/profile` | 已认证 | 获取当前用户信息 |
| PUT | `/api/v1/auth/password` | 已认证 | 修改密码 |

### 7.2 用户管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/users` | admin | 用户列表（分页） |
| POST | `/api/v1/users` | admin | 创建用户 |
| DELETE | `/api/v1/users/:id` | admin | 删除用户 |
| GET | `/api/v1/users/applications` | admin | 查看账号申请列表 |
| POST | `/api/v1/users/applications/:id/approve` | admin | 审批通过（自动生成密码） |
| POST | `/api/v1/users/applications/:id/reject` | admin | 拒绝申请 |

### 7.3 能耗数据

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/energy/summary` | 已认证 | 能耗汇总（按能源类型） |
| GET | `/api/v1/energy/types` | 已认证 | 能源类型列表 |
| GET | `/api/v1/energy/realtime` | 已认证 | 实时能耗读数（模拟器数据） |
| GET | `/api/v1/energy/trend` | 已认证 | 趋势数据（按小时聚合） |

### 7.4 告警管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/alerts` | 已认证 | 告警列表（分页） |
| GET | `/api/v1/alerts/active` | 已认证 | 活跃告警（未确认） |
| PUT | `/api/v1/alerts/:id/confirm` | 已认证 | 确认告警 |
| PUT | `/api/v1/alerts/:id/resolve` | 已认证 | 解除告警 |
| GET | `/api/v1/alerts/rules` | manager+ | 告警规则列表 |
| POST | `/api/v1/alerts/rules` | manager+ | 创建告警规则 |

### 7.5 设备管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/devices` | 已认证 | 设备列表（分页） |
| GET | `/api/v1/devices/:id` | 已认证 | 设备详情 |
| POST | `/api/v1/devices` | manager+ | 创建设备 |
| PUT | `/api/v1/devices/:id` | manager+ | 更新设备 |
| DELETE | `/api/v1/devices/:id` | admin | 删除设备 |

### 7.6 产线班组

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/production/lines` | 已认证 | 产线列表 |
| GET | `/api/v1/production/teams` | 已认证 | 班组列表 |
| POST | `/api/v1/production/lines` | manager+ | 创建产线 |
| POST | `/api/v1/production/teams` | manager+ | 创建班组 |
| POST | `/api/v1/production/bind` | manager+ | 绑定产线班组 |

### 7.7 KPI 管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/kpi` | 已认证 | KPI 列表 |
| POST | `/api/v1/kpi` | manager+ | 创建 KPI 目标 |

### 7.8 AI 智能分析

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/ai/anomaly/current` | 已认证 | 当前异常检测结果 |
| GET | `/api/v1/ai/recommend` | 已认证 | 节能建议列表 |
| GET | `/api/v1/ai/efficiency` | 已认证 | 产线能效评分 |
| GET | `/api/v1/ai/forecast` | 已认证 | 未来 24h 能耗预测 |

### 7.9 统一响应格式

```json
// 成功
{ "code": 0, "message": "success", "data": { ... } }

// 分页
{ "code": 0, "message": "success", "data": [...], "meta": { "total": 100, "page": 1, "page_size": 20 } }

// 错误
{ "code": 1001, "message": "bad request", "data": null }
```

| code | HTTP Status | 含义 |
|------|-------------|------|
| 0 | 200 | 成功 |
| 1001 | 400 | 请求参数错误 |
| 1002 | 401 | 认证失败/Token无效 |
| 1003 | 403 | 权限不足 |
| 1004 | 404 | 资源不存在 |
| 1005 | 500 | 服务器内部错误 |

---

## 8. 种子数据一览

| 数据 | 数量 | 说明 |
|------|------|------|
| 用户 | 4 | admin/manager/operator/viewer |
| 产线 | 4 | 合成氨A/B、尿素C、甲醇D |
| 班组 | 4 | 甲/乙/丙/丁班 |
| 产线-班组绑定 | 16 | 每条产线绑定所有 4 个班组 |
| 设备 | 8 | 覆盖电力/水/天然气/蒸汽/压缩空气 |
| 告警规则 | 5 | 每种能源类型一条阈值规则 |
| 告警记录 | 20 | 近 7 天历史告警 |
| KPI 目标 | 20 | 7 月和 8 月数据 |
| 账号申请 | 3 | 待审批/已通过/已拒绝各一 |

---

## 9. 部署指南

### 9.1 Docker 部署（推荐）

```bash
# 启动全部服务
docker compose up -d

# 查看日志
docker logs -f project-backend-1

# 停止服务
docker compose down

# 重建后端镜像
docker compose build backend --no-cache
docker compose up -d

# 完全重置（含数据库）
docker compose down -v
docker compose up -d
```

### 9.2 本地开发

```bash
# 1. 启动数据库和缓存
docker compose up -d postgres redis

# 2. 启动后端（backend 目录）
cd backend
GOFLAGS=-mod=vendor go run cmd/server/main.go

# 3. 启动前端（frontend 目录，另开终端）
cd frontend
npm install
npm run dev

# 4. 访问 http://localhost:3000
```

### 9.3 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| DB_HOST | localhost | PostgreSQL 地址 |
| DB_PORT | 5432 | PostgreSQL 端口 |
| DB_USER | em_user | 数据库用户 |
| DB_PASSWORD | em_password | 数据库密码 |
| REDIS_HOST | localhost | Redis 地址 |
| JWT_SECRET | (config 中设置) | JWT 签名密钥 |

---

## 10. 项目目录结构

```
energy-monitor/
├── backend/                          # Go 后端服务
│   ├── cmd/server/main.go            # 应用入口 + 种子数据函数
│   ├── cmd/server/seed.go            # 额外种子数据（告警/申请/KPI）
│   ├── config/config.yaml            # 配置文件
│   ├── migrations/                   # 8 个 SQL 迁移脚本
│   │   ├── 001_create_users.sql
│   │   ├── 002_create_production.sql
│   │   ├── 003_create_devices.sql
│   │   ├── 004_create_alerts.sql
│   │   ├── 005_create_reports.sql
│   │   ├── 006_seed_admin.sql
│   │   ├── 007_migrations_seed.sql (已合并到 Go)
│   │   └── 008_create_applications.sql
│   ├── internal/
│   │   ├── api/handler/              # 请求处理器（10个）
│   │   ├── api/middleware/           # JWT/CORS/日志中间件
│   │   ├── api/router/router.go     # 路由注册
│   │   ├── service/                  # 业务逻辑层（7个Service）
│   │   ├── repository/postgres/     # 数据访问层
│   │   ├── model/                    # 数据模型
│   │   ├── simulator/simulator.go   # 数据模拟器引擎
│   │   ├── collector/               # 数据采集（框架）
│   │   ├── analysis/                # 统计分析
│   │   └── report/                  # 报告生成器
│   ├── pkg/                          # 公共工具
│   └── Dockerfile
├── frontend/                         # React 前端
│   ├── src/
│   │   ├── components/              # 通用组件
│   │   ├── pages/                   # 13个页面
│   │   ├── hooks/                   # 自定义 Hooks
│   │   ├── services/                # API 封装
│   │   ├── store/                   # Zustand 状态管理
│   │   ├── types/                   # TypeScript 类型
│   │   └── styles/                  # 设计系统 CSS
│   └── Dockerfile
├── ai-engine/                        # AI 引擎（Python FastAPI 框架）
├── docs/                             # 项目文档
└── docker-compose.yml
```

---

## 11. 开发日志摘要

| 日期 | 版本 | 内容 |
|------|------|------|
| 2026-07-07 | v0.1.0 | 一期基础平台编码实现（Go后端+React前端+Docker配置+AI引擎框架） |
| 2026-07-08 | v0.2.0 | 修复 Docker 构建错误、数据库连接配置 |
| 2026-07-08 | v0.3.0 | 数据模拟器 + 种子数据系统 + 实时 API |
| 2026-07-08 | v0.4.0 | 前端设计系统重构（lucide图标+CSS tokens+Google Fonts） |
| 2026-07-08 | v0.5.0 | AI 智能分析（异常检测+节能建议+能效评分+24h预测） |
| 2026-07-08 | v0.6.0 | 角色权限分离 + 账号申请审批流程 |
| 2026-07-08 | v0.7.0 | 实时数据轮询 + 新建功能修复 + 表单格式指引 |
| 2026-07-08 | v0.8.0 | 种子数据完善：20条告警 + 账号申请样例 + KPI数据扩展 |
 | 2026-07-08 | v0.8.1 | 删除标杆对标模块，增加 KPI 数据量 |
 | 2026-07-08 | v0.9.0 | 修复用户管理页面因模板残留无法加载的bug；修复告警排序，已确认排最前、已解决排最后 |
 | 2026-07-10 | v0.9.1 | 管理员可重置用户密码；申请审批列表待审批排最前；管理员可删除已处理申请记录 |
| 2026-07-11 | v1.0.0 | 完成实践报告文档：补充系统实现、用户手册、实训总结三节内容 |
