# 开发日志

> 本项目开发日志，记录每次修改的内容、原因和影响范围。
> 每次代码修改后都需要更新此文件。

---

## 2026-07-07

### v0.0.1 - 技术方案设计

**修改内容**：
- 创建 PRD.md: 产品需求文档，定义项目目标、用户故事和实施决策
- 创建 TECHNICAL_PLAN.md: 技术方案文档，包括项目目录结构、数据库设计、核心 API 接口、前端页面路由、Docker 部署方案和安全设计

**涉及模块**：
- docs/ 目录下的所有文档

**说明**：
- 项目处于设计阶段，尚未进入编码实现
- 后端采用 Go (Gin) + PostgreSQL + TDengine + Redis
- 前端采用 React 18 + TypeScript + Vite + ECharts + Zustand
- AI 引擎作为独立 Python FastAPI 服务
- 部署使用 Docker + Docker Compose 编排
- 分四期实施：基础平台 -> 分析与告警 -> AI 智能 -> 优化完善

**下一步计划**：
- 一期编码：项目初始化、数据库建表、基础 CRUD API、设备采集管理、看板展示


 ## 2026-07-07
 
 ### v0.1.0 - 一期基础平台编码实现
 
 **修改内容**：
 - 完成 Go 后端全部基础模块编码
 - 完成 React 前端全部页面编码
 - 完成 AI 引擎 (Python FastAPI) 基础框架
 - 完成 Docker 部署配置
 
 **后端模块**：
 - 数据模型层：11 个 Go 结构体定义
 - 数据访问层：7 个 PostgreSQL Repository + TDengine ReadingRepo
 - 服务层：7 个 Service
 - API 处理器：9 个 handler + JWT 中间件
 - 采集模块、分析模块、AI 客户端、报告生成器
 - 5 个 SQL 迁移文件
 
 **前端模块**：
 - 类型定义、7 个 API 服务模块、Zustand 状态管理
 - 布局组件、3 个 ECharts 图表组件、通用组件
 - 13 个页面
 
 **AI 引擎**：
 - FastAPI 基础应用 + 3 个模型
 
 **部署配置**：
 - 3 个 Dockerfile、3 个 Docker Compose 文件
 
 **说明**：一期基础平台编码完成。AI 引擎和数据采集模块为框架实现，需要后续阶段完善。


 ## 2026-07-08
 
 ### 修复 - 前端构建错误与 Docker 配置
 
 **修复内容**：
 - 修复 `UserManagement.tsx` 中 `getUsers` 和 `deleteUser` 在 `services/auth.ts` 中缺失的问题，新增两个导出函数
 - 移除所有 `docker-compose.yml` 中的弃用 `version` 属性
 - 清理 `backend/gen_all.py` 临时文件

## 2026-07-08

### 修复 - Docker 配置

**修复内容**：
- 移除所有 docker-compose.yml 中弃用的 version 属性
- 修正 TDengine 镜像标签 tdengine/tdengine:3.0 -> tdengine/tdengine:3.3.1.0（原标签不存在）
- 注意：Docker Hub 镜像拉取需要网络连接，当前环境无互联网访问


## 2026-07-08

### 修复 - Docker 构建编译错误

**修复内容**：
- 移除 uth_handler.go 中未使用的 
et/http 导入
- 将 ll_repos.go 从错误的 epository/postgres/ 移动到正确的 internal/repository/postgres/ 目录
- 删除残留的空目录 epository/
- 验证：go build ./... 通过，无编译错误


## 2026-07-08

### 新增 - 默认管理员账号

- 创建 migrations/006_seed_admin.sql，插入默认管理员用户
- 用户名: admin / 密码: admin123
- 密码已使用 bcrypt 哈希存储

## 2026-07-08

### 修复 - Dockerfile 改用 vendor 构建

**问题**：Dockerfile 中同时存在 go mod download（联网下载）和 go build -mod=vendor（本地编译），两者矛盾。在中国的服务器上 go mod download 连接 proxy.golang.org 超时，构建卡在第5行。

**修复**：删除 COPY go.mod + go mod download 步骤，直接用 COPY . . 复制全部代码（含 vendor 目录），通过 -mod=vendor 本地编译，构建不再需要联网。

**验证**：GOPROXY=off go build -mod=vendor ./... 编译通过，无错误。

## 2026-07-08

### 修复 - 数据库连接配置导致登录失败

**问题**：在 Docker 容器内运行时，config.yaml 中 database.host: 

## 2026-07-08

### Fix - DB connection config causing login failure

config.go now reads DB_HOST/DB_PORT/REDIS_HOST env vars; docker-compose passes DB_HOST=postgres

## 2026-07-08

### Fix - DB connection retry + healthcheck

postgres.go: add retry loop (up to 30 attempts, 2s interval)
main.go: exit with Fatal if DB unavailable (Docker auto-restarts)
docker-compose: add healthcheck to postgres, condition: service_healthy

## 2026-07-08

### Fix - SQL migrations never executed (root cause of login failure)

**Problem**: The users table was never created and the admin user was never seeded,
because the SQL files in backend/migrations/ were never executed at startup.
Every login attempt failed with "invalid username or password".

**Fix**:
- Created backend/migrations/embed.go: embeds all .sql files into the Go binary
  using Go 1.16 embed directive
- Created pkg/database/migrator.go: reads embedded SQL files sorted by name,
  executes each one in order
- Modified main.go: calls RunMigrations immediately after DB connection
- Modified config.go: added DB_USER / DB_PASSWORD environment variable overrides
- Modified docker-compose.yml: passes DB_USER and DB_PASSWORD to backend container

**Scope**: All database-dependent features (login, devices, energy, alerts, etc.)

**Verification**: go build ./... and go vet ./... pass

## 2026-07-08

### Feat - 前端全面美化和设计系统重构

**目标**：为工业能耗监测系统建立专属视觉设计系统，摆脱模板化 UI。

**设计思路**：
- "控制室"工业风：深色导航栏 + 翠绿色能源脉冲条 + 干净的功能区
- 定制设计令牌系统（CSS 变量）：色彩、排版、间距、卡片样式
- 签名元素：侧边栏顶部带动画的能量脉冲横条

**具体修改**：
- 安装 lucide-react 图标库，所有 emoji 图标替换为专业 SVG 图标
- 创建 src/styles/tokens.css：17 个设计令牌变量（色彩、字体、间距、阴影等）
- 创建 src/styles/global.css：20+ 个 CSS 工具类（卡片、表格、表单、徽章、按钮等）
- 更新 index.html：接入 Google Fonts（Inter + JetBrains Mono）

**组件重写**：
- Login.tsx：工业风渐变背景、脉冲光效、图标前缀输入框、密码显隐、加载状态
- Sidebar.tsx：能量脉冲动画条、lucide 图标、活动指示条（绿色左侧边框可折叠）
- Header.tsx：自动更新时间、用户头像圆形徽章、面包屑导航
- MainLayout.tsx：fade-in 入场动画
- EnergyDashboard.tsx：重写统计卡片（StatCard 组件）、ECharts 卡片容器
- StatCard.tsx：新建通用统计卡片组件，支持图标、颜色、变化指示
- AlertPanel.tsx：严重级别圆点指示器、悬停阴影、徽章样式
- DataTable.tsx：使用全局 data-table CSS 类

**统一样式适配**（批量更新 11 个页面）：
- 使用 page-heading / card / data-table / btn-primary / form-input 等 CSS 类
- 使用 badge / tab-bar / pagination 等工具类
- 替换所有内联样式为设计令牌变量

**验证**：tsc --noEmit 通过，vite build 构建成功（7.45s，1.3MB JS + 7.2KB CSS）

## 2026-07-08

### Feat - 后端功能完善：数据模拟器 + 实时 API + 种子数据

**目标**：解决"没有数据、页面空白"的问题，实现实时数据驱动。

**数据模拟器**（internal/simulator/simulator.go）：
- 后台协程每30秒生成一次能耗数据
- 峰谷平模型：早高峰 8-12 时 +30%，夜间 23-6 时 -60%
- 每次加随机噪声 ±6%，5% 概率触发异常峰值生成告警
- 启动时回填7天历史数据（每小时一个采样点）
- 数据写入 manual_data_entries 表 + 内存缓存供实时 API

**种子数据**：
- 4个用户：admin / manager(manager123) / operator / viewer
- 4条产线：合成氨A/B、尿素C、甲醇D
- 4个班组：甲/乙/丙/丁班，16个产线-班组绑定
- 8个设备：覆盖电力/水/天然气/蒸汽/压缩空气
- 5条告警规则 + 8个KPI月度目标

**新增 API**：
- GET /api/v1/energy/realtime — 实时能耗数据（5种能源类型的当前值、累计值、趋势）
- GET /api/v1/energy/trend?hours=24&type=electricity — 历史趋势
- POST /api/v1/users — 管理员创建用户（含 bcrypt 加密）

**验证**：go build ./... 通过，Docker 启动正常，API 返回数据

## 2026-07-08

### Docs - 完善项目文档（更新 README + 技术方案）

**更新内容**：
- 全面重写 README.md：系统架构图、完整功能列表、用户角色权限表
- 数据库 ER 关系、完整 API 接口文档（含权限说明）
- 账号申请审批流程图、种子数据一览
- 部署指南、环境变量表、开发日志摘要
- 更新 TECHNICAL_PLAN.md 版本号至 v1.1
- 更新数据库设计和 API 接口列表，反映新增功能
- 移除已删除的标杆对标模块说明
