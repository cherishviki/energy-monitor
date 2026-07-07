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

`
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
`

## 快速开始

### 开发环境

`ash
# 克隆仓库
git clone <repo-url>
cd energy-monitor

# 启动开发环境
docker compose -f docker/development/docker-compose.yml up -d
`

### 本地开发

`ash
# 后端
cd backend
go mod tidy
go run cmd/server/main.go

# 前端
cd frontend
npm install
npm run dev
`

## 文档

- [产品需求文档](docs/PRD.md)
- [技术方案](docs/TECHNICAL_PLAN.md)
- [开发日志](docs/DEV_LOG.md)

## 分阶段计划

| 阶段 | 内容 |
|------|------|
| 一期 | 基础平台: 项目初始化、DB建表、CRUD API、采集管理、看板 |
| 二期 | 分析与告警: 多维统计、趋势预测、告警引擎、报告生成 |
| 三期 | AI智能: 异常检测、排程优化、节能推荐 |
| 四期 | 完善: KPI管理、标杆对标、性能优化、文档 |
