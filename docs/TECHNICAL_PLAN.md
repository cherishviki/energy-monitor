# 能耗监测与优化系统 - 技术方案

> 文档版本：v1.0
> 创建日期：2026-07-07
> 状态：评审中

---

## 1. 项目概述

### 1.1 项目目标

建设能源化工企业能耗监测与优化系统，实现水、电、气等能源数据的实时采集、多维度统计分析、AI驱动的异常识别与优化建议，以及自动化的报告生成能力。

### 1.2 技术栈选型

| 层级 | 技术选型 | 说明 |
|------|---------|------|
| 前端 | React 18 + TypeScript + Vite | SPA单页应用 |
| 前端可视化 | ECharts 5 | 能耗图表、仪表盘、热力图 |
| 前端状态管理 | Zustand | 轻量级状态管理 |
| 后端 | Go 1.22+ (Gin框架) | RESTful API 服务 |
| 关系型数据库 | PostgreSQL 15+ | 业务数据存储 |
| 时序数据库 | TDengine 3.x | 高频能耗时序数据 |
| 缓存 | Redis 7+ | 热点数据缓存、消息队列 |
| 容器化 | Docker + Docker Compose | 环境编排 |
| AI引擎 | Python (FastAPI) 独立服务 | 异常检测、排程优化、方案推荐 |

## 2. 项目目录结构

`
energy-monitor/
├── backend/                          # Go 后端服务
│   ├── cmd/server/main.go            # 应用入口
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handler/              # 请求处理器
│   │   │   ├── middleware/           # 中间件 (JWT/CORS/日志/限流)
│   │   │   └── router/router.go      # 路由注册
│   │   ├── service/                  # 业务逻辑层
│   │   ├── repository/               # 数据访问层 (postgres/tdengine)
│   │   ├── model/                    # 数据模型
│   │   ├── collector/                # 数据采集 (Modbus/MQTT/OPC UA)
│   │   ├── analysis/                 # 多维分析
│   │   ├── ai/                       # AI 引擎 HTTP 客户端
│   │   └── report/                   # 报告生成
│   ├── pkg/                          # 公共工具
│   ├── config/                       # 配置文件
│   ├── migrations/                   # 数据库迁移脚本
│   ├── go.mod / go.sum
│   └── Dockerfile
├── frontend/                         # React 前端
│   ├── src/
│   │   ├── components/               # 通用组件
│   │   ├── pages/                    # 页面
│   │   ├── hooks/                    # 自定义 Hooks
│   │   ├── services/                 # API 封装
│   │   ├── store/                    # Zustand 状态管理
│   │   ├── types/                    # TypeScript 类型
│   │   └── utils/                    # 工具函数
│   ├── Dockerfile
│   └── package.json
├── ai-engine/                        # AI 引擎 (Python FastAPI)
│   ├── api/routes/
│   ├── models/
│   ├── services/
│   ├── Dockerfile
│   └── requirements.txt
├── docker/                           # Docker 配置
├── docs/                             # 文档
├── scripts/                          # 辅助脚本
├── docker-compose.yml
├── .gitignore
└── README.md
`

## 3. 数据库设计

### 3.1 关系型数据库 (PostgreSQL)

#### 表清单

| 表名 | 说明 | 核心字段 |
|------|------|---------|
| users | 用户表 | id, username, password_hash, role_id, real_name, phone, email, status |
| roles | 角色表 | id, role_name, description, permissions |
| production_lines | 产线表 | id, line_name, line_code, area, description, status |
| teams | 班组表 | id, team_name, team_code, leader_id, shift_type |
| line_team_bind | 产线班组关联 | line_id, team_id, effective_date |
| devices | 仪表/设备表 | id, device_name, device_code, energy_type_id, line_id, protocol_type, protocol_config, status, collect_interval |
| energy_types | 能源类型表 | id, type_code, type_name, unit, price_per_unit, carbon_factor |
| alert_rules | 告警规则表 | id, rule_name, device_id, alert_type, condition, severity, enabled, cooldown_minutes |
| alerts | 告警记录表 | id, rule_id, device_id, alert_time, actual_value, threshold_value, status |
| kpi_targets | KPI目标表 | id, line_id, team_id, energy_type_id, target_period, target_value, actual_value |
| reports | 报告表 | id, report_name, report_type, period_start, period_end, file_path, status |
| manual_data_entries | 手动录入表 | id, device_id, energy_type_id, reading_time, value, entered_by |

### 3.2 时序数据库 (TDengine)

超级表定义:

`sql
CREATE STABLE energy_readings (
    ts          TIMESTAMP,
    device_id   BIGINT,
    energy_type VARCHAR(16),
    value       DOUBLE,        -- 瞬时值
    total       DOUBLE,        -- 累计值
    quality     TINYINT        -- 数据质量: 0正常 1可疑 2无效
) TAGS (
    line_id     BIGINT,
    unit        VARCHAR(16)
);
`

按设备创建子表。保留策略: 原始数据 90 天, 1小时聚合 1 年, 1天聚合永久。

## 4. 核心 API 接口

### 4.1 规范

- 基础路径: /api/v1
- 认证: JWT Bearer Token
- 统一响应: { "code": 0, "message": "success", "data": {}, "meta": {} }

### 4.2 接口列表

| 模块 | 方法 | 路径 | 权限 |
|------|------|------|------|
| 认证 | POST | /api/v1/auth/login | 公开 |
| 认证 | POST | /api/v1/auth/refresh | 公开 |
| 认证 | GET | /api/v1/auth/profile | 已认证 |
| 用户 | CRUD | /api/v1/users | admin |
| 角色 | CRUD | /api/v1/roles | admin |
| 设备 | LIST | /api/v1/devices | 已认证 |
| 设备 | CRUD | /api/v1/devices/{id} | admin/manager |
| 设备 | GET | /api/v1/devices/{id}/readings | 已认证 |
| 采集 | CRUD | /api/v1/collectors/configs | admin/manager |
| 采集 | POST | /api/v1/collectors/manual-entry | operator |
| 能耗 | GET | /api/v1/energy/real-time | 已认证 |
| 能耗 | GET | /api/v1/energy/summary | 已认证 |
| 能耗 | GET | /api/v1/energy/by-line | 已认证 |
| 能耗 | GET | /api/v1/energy/by-team | 已认证 |
| 能耗 | GET | /api/v1/energy/by-period | 已认证 |
| 能耗 | GET | /api/v1/energy/trend | 已认证 |
| 能耗 | GET | /api/v1/energy/comparison | 已认证 |
| 能耗 | GET | /api/v1/energy/peak-valley | 已认证 |
| 能耗 | GET | /api/v1/energy/rank | 已认证 |
| 告警 | LIST | /api/v1/alerts | 已认证 |
| 告警 | GET | /api/v1/alerts/active | 已认证 |
| 告警 | PUT | /api/v1/alerts/{id}/confirm|resolve | operator |
| 告警 | CRUD | /api/v1/alerts/rules | admin/manager |
| 产线 | CRUD | /api/v1/production/lines | admin/manager |
| 班组 | CRUD | /api/v1/production/teams | admin/manager |
| 对标 | GET | /api/v1/benchmark/comparison | 已认证 |
| KPI | CRUD | /api/v1/kpi | admin/manager |
| AI | GET | /api/v1/ai/anomaly/current | 已认证 |
| AI | POST | /api/v1/ai/schedule/optimize | manager |
| AI | POST | /api/v1/ai/recommend/plan | manager |
| 报告 | CRUD | /api/v1/reports | 已认证 |
| 报告 | POST | /api/v1/reports/generate | operator |
| WS | WS | /ws/v1/energy/realtime | 已认证 |
| WS | WS | /ws/v1/alerts/realtime | 已认证 |

## 5. 前端页面

| 路径 | 页面 | 权限 |
|------|------|------|
| /login | 登录 | 公开 |
| /dashboard | 能耗总览看板 | 已认证 |
| /dashboard/production/:id | 产线仪表盘 | 已认证 |
| /analysis/multi-dim | 多维分析 | 已认证 |
| /analysis/trend | 趋势分析 | 已认证 |
| /analysis/benchmark | 标杆对标 | 已认证 |
| /analysis/peak-valley | 峰谷分析 | 已认证 |
| /alert | 告警面板 | 已认证 |
| /alert/rules | 告警规则管理 | manager+ |
| /report | 报告列表 | 已认证 |
| /report/generate | 生成报告 | operator+ |
| /device | 设备列表 | 已认证 |
| /device/config | 采集配置 | manager+ |
| /settings/lines|teams|users|kpi|ai | 系统设置 | 按角色 |

## 6. Docker 部署

| 服务 | 镜像 | 端口 |
|------|------|------|
| postgres | postgres:15-alpine | 5432 |
| tdengine | tdengine/tdengine:3.0 | 6030,6041 |
| redis | redis:7-alpine | 6379 |
| backend | 本地构建 (Go) | 8080 |
| ai-engine | 本地构建 (Python) | 8000 |
| frontend | 本地构建 (Nginx) | 80 |
| nginx | nginx:alpine | 443 |

## 7. 安全设计

- JWT 双 Token (Access 2h + Refresh 7d)
- RBAC 细粒度权限
- bcrypt 密码哈希
- API 限流
- HTTPS 传输加密
- 操作审计日志

## 8. 分阶段计划

| 阶段 | 内容 | 工作项 |
|------|------|--------|
| 一期 | 基础平台 | 项目初始化、DB建表、CRUD API、采集管理、看板、Docker |
| 二期 | 分析与告警 | 多维统计、趋势预测、告警引擎、报告生成 |
| 三期 | AI智能 | 异常检测、排程优化、节能推荐 |
| 四期 | 完善 | KPI管理、标杆对标、性能优化、文档 |

