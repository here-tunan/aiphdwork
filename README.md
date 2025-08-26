# PhD Job Platform - 博士求职平台

一个专为博士和企业打造的高质量求职招聘平台，采用前后端分离架构设计。

## 项目概述

本平台旨在帮助求职者（特别是博士）发现优质的企业招聘信息，同时协助企业找到高质量的求职者，搭建双向匹配的招聘生态。

## 技术栈

### 后端
- **语言**: Go
- **Web框架**: Fiber (高性能 Express 风格的 Web 框架)
- **ORM框架**: XORM (轻量级、高性能的 ORM)
- **架构模式**: 领域驱动设计 (Domain-Driven Design, DDD)
- **数据库**: MySQL / SQLite (可切换)

### 前端
- **框架**: Next.js (React全栈框架)
- **语言**: TypeScript
- **样式框架**: Tailwind CSS
- **状态管理**: 待定 (可选 Zustand/Redux Toolkit)

## 功能模块

### 1. 用户认证系统
- 用户注册/登录
- JWT Token认证
- 密码找回

### 2. 用户角色管理
- **管理员**: 系统管理、用户管理、数据审核
- **企业用户**: 发布招聘信息、查看求职者简历
- **求职者用户**: 浏览职位、投递简历、管理个人信息

### 3. 官网首页
- 平台介绍与价值主张
- 功能特性展示
- 用户注册/登录入口
- 企业和求职者引导页面
- 平台数据统计展示

### 4. 统一登录门户
- 统一的登录入口
- 用户注册功能
- 基于角色的路由跳转
- 登录后自动跳转到对应的后台页面

### 5. 管理员后台系统
- 用户管理与审核
- 企业认证管理
- 招聘信息审核
- 数据统计与分析
- 系统配置管理
- 平台运营数据

### 6. 企业后台系统
- 企业信息管理与认证
- 招聘项目发布与管理
- 求职者简历浏览与筛选
- 面试安排与管理
- 招聘数据统计
- 企业品牌展示

### 7. 求职者后台系统
- 个人信息维护
- 简历管理与优化
- 职位搜索与筛选
- 申请记录追踪
- 面试安排查看
- 求职进度管理

### 8. 招聘信息管理
- 职位信息发布
- 职位分类与标签
- 搜索与筛选功能
- 智能推荐算法

## 项目结构

```
phd-job-platform/
├── backend/                 # 后端服务
│   ├── cmd/                # 应用入口
│   ├── internal/           # 内部包
│   │   ├── domain/        # 领域层
│   │   ├── application/   # 应用层
│   │   ├── infrastructure/# 基础设施层
│   │   └── interfaces/    # 接口层
│   ├── pkg/               # 共享包
│   ├── configs/           # 配置文件
│   └── migrations/        # 数据库迁移
├── frontend/              # 前端应用
│   ├── src/
│   │   ├── app/          # Next.js App Router
│   │   │   ├── (home)/  # 官网首页
│   │   │   ├── auth/    # 统一登录页面
│   │   │   ├── admin/   # 管理员后台
│   │   │   ├── company/ # 企业后台
│   │   │   ├── jobseeker/ # 求职者后台
│   │   │   └── api/     # API路由
│   │   ├── components/   # 可复用组件
│   │   │   ├── home/    # 官网组件
│   │   │   ├── admin/   # 管理员组件
│   │   │   ├── company/ # 企业组件
│   │   │   ├── jobseeker/ # 求职者组件
│   │   │   └── shared/  # 通用组件
│   │   ├── lib/         # 工具函数
│   │   └── types/       # TypeScript类型定义
│   ├── public/          # 静态资源
│   └── styles/          # 样式文件
├── docs/                # 项目文档
├── docker-compose.yml   # Docker编排文件
└── README.md           # 项目说明
```

## DDD架构设计

### 领域层 (Domain)
- 用户聚合 (User Aggregate)
- 企业聚合 (Company Aggregate)
- 招聘信息聚合 (Job Aggregate)
- 申请记录聚合 (Application Aggregate)

### 应用层 (Application)
- 用户服务 (User Service)
- 认证服务 (Auth Service)
- 招聘服务 (Job Service)
- 通知服务 (Notification Service)

### 基础设施层 (Infrastructure)
- 数据库仓储实现
- 外部服务集成
- 缓存层
- 消息队列

### 接口层 (Interfaces)
- HTTP API 控制器
- 中间件
- 数据传输对象 (DTO)

## 数据库设计

### 核心实体
1. **用户 (Users)**
   - 基本信息、角色、认证信息

2. **企业 (Companies)**
   - 企业基本信息、认证状态

3. **招聘信息 (Jobs)**
   - 职位详情、要求、薪资范围

4. **求职者档案 (Profiles)**
   - 教育背景、工作经历、技能

5. **申请记录 (Applications)**
   - 申请状态、时间记录

## 开发计划

### Phase 1: 基础架构搭建
- [ ] 后端项目初始化
- [ ] 数据库设计与迁移
- [ ] 前端项目初始化
- [ ] 基础认证系统

### Phase 2: 核心功能开发
- [ ] 官网首页开发
- [ ] 用户管理系统
- [ ] 企业信息管理
- [ ] 招聘信息发布

### Phase 3: 三个后台系统开发
- [ ] 管理员后台系统
- [ ] 企业后台系统
- [ ] 求职者后台系统
- [ ] 搜索与推荐功能

### Phase 4: 优化与部署
- [ ] 性能优化
- [ ] 安全加固
- [ ] 部署配置

## 环境要求

### 开发环境
- Go 1.21+
- Node.js 18+
- MySQL 8.0+ 或 SQLite 3
- Git

### 推荐开发工具
- VSCode / GoLand
- Postman (API测试)
- MySQL Workbench / TablePlus

## 快速开始

```bash
# 克隆项目
git clone <repository-url>
cd phd-job-platform

# 后端设置
cd backend
go mod init phd-job-platform
go mod tidy
go run cmd/server/main.go

# 前端设置
cd frontend
npm install
npm run dev
```

## 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 联系方式

如有问题或建议，请联系项目维护者。