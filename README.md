# 能源化工企业能耗监测与优化系统

能源化工企业能耗监测与优化系统，实现水、电、气等能源数据的实时采集、多维度统计分析、AI 驱动的异常识别与优化建议，以及自动化的报告生成能力。

## 技术栈

| 层级 | 技术选型 |
|------|---------|
| 前端 | React 18 + TypeScript + Vite + ECharts + Zustand |
| 后端 | Go 1.22+ (Gin 框架) |
| 关系型数据库 | PostgreSQL 15+ |
| 时序数据库 | TDengine 3.x |
| 缓存 | Redis 7+ |
| AI 引擎 | Python (FastAPI) 独立服务 |
| 容器化 | Docker + Docker Compose |

## 目录结构

```
energy-monitor/
├── backend/         # Go 后端服务
├── frontend/        # React 前端
├── ai-engine/       # AI 引擎 (Python FastAPI)
├── docker/          # Docker 配置
├── docs/            # 项目文档
│   ├── PRD.md              # 产品需求文档
│   ├── TECHNICAL_PLAN.md   # 技术方案
│   └── DEV_LOG.md          # 开发日志
└── scripts/         # 辅助脚本
```

## 快速开始

> **重要**：首次启动时，后端会自动执行 `backend/migrations/` 下的 SQL 迁移脚本，
> 创建数据库表并插入默认管理员账号。

**默认管理员账号**

| 用户名 | 密码 |
|--------|------|
| admin  | admin123 |

### 开发环境

```bash
# 克隆仓库
git clone <repo-url>
cd energy-monitor

# 启动开发环境
docker compose -f docker/development/docker-compose.yml up -d
```

### 本地开发

```bash
# 后端
cd backend
GOFLAGS=-mod=vendor go run cmd/server/main.go

# 前端
cd frontend
npm install
npm run dev
```

## 文档

- [产品需求文档](docs/PRD.md)
- [技术方案](docs/TECHNICAL_PLAN.md)
- [开发日志](docs/DEV_LOG.md)

## 常见问题

### 登录提示"用户名或密码错误"

1. 确认数据库连接正常（后端启动日志无 PostgreSQL 连接错误）
2. 确认数据库密码与 `backend/config/config.yaml` 一致
3. 使用默认账号 **admin / admin123** 登录
4. 如果使用 Docker 部署，检查 `docker-compose.yml` 中的 `DB_PASSWORD` 环境变量
   是否与 PostgreSQL 容器的 `POSTGRES_PASSWORD` 一致

### 本地启动后数据库连接失败

确保本地 PostgreSQL 已启动，并创建了对应的数据库和用户：

```sql
CREATE USER em_user WITH PASSWORD 'em_password';
CREATE DATABASE energy_monitor OWNER em_user;
```

## 分阶段计划

| 阶段 | 内容 |
|------|------|
| 一期 | 基础平台: 项目初始化、DB建表、CRUD API、采集管理、看板 |
| 二期 | 分析与告警: 多维统计、趋势预测、告警引擎、报告生成 |
| 三期 | AI智能: 异常检测、排程优化、节能推荐 |
| 四期 | 完善: KPI管理、标杆对标、性能优化、文档 |
