# MVP v1.0 - 7周开发计划

## 开发能力评估
- **总周期**: 7周（前后端+运维）
- **可用时间**: 工作日晚上 + 周末，约15-20小时/周
- **功能**: MVP-v1.0
- **计费**: 全部按照每周15小时，每小时60元计费。
---

## Week 1: 项目基础架构搭建
**目标**: 完成前后端基础框架，建立开发环境

### 后端任务 (60%) ✅ 100%完成
- [x] 项目目录结构创建
- [x] Go项目初始化 (go mod init)
- [x] Fiber框架集成和基础配置
- [x] XORM集成和SQLite数据库连接
- [x] 数据库模型设计和创建
  - users, companies, jobseekers, jobs, applications
- [x] 数据库迁移脚本编写
- [x] 基础中间件设置 (CORS, 日志, 错误处理)
- [x] 项目配置管理 (环境变量)
- [x] 领域实体开发 (User, Company, Job, Jobseeker, Application)
- [x] 值对象开发 (Email, Password, Role) + 100%测试覆盖
- [x] 完整DDD架构实现

### 前端任务 (40%) ✅ 100%完成
- [x] Next.js 15项目初始化 (升级到最新版本)
- [x] TypeScript + Tailwind CSS配置
- [x] 基础项目结构创建
- [x] 路由结构规划 (/auth, /dashboard, /jobs)
- [x] 公共组件库搭建 (Button, Card, Input等UI组件)
- [x] API客户端封装 (完整的HTTP客户端)
- [x] 认证Provider和状态管理
- [x] 官网首页基础版本

### Week 1验收标准 ✅ 全部通过
- [x] 后端服务器能成功启动，端口正常监听
- [x] 数据库连接正常，表结构创建成功
- [x] 前端开发服务器启动，基础页面可访问
- [x] 前端项目构建成功
- [x] 领域层测试100%通过

**预计时间**: 15小时

---

## Week 2: 邮件服务和上传功能集成
**目标**: 集成邮件服务和阿里云OSS，为邮箱验证和文件上传做准备

### 后端任务 (80%)
- [ ] 阿里云OSS SDK集成
  - OSS配置管理
  - 文件上传服务封装
  - 图片压缩和格式转换
- [ ] 邮件服务集成
  - SMTP配置 (阿里云邮件推送)
  - 邮件模板设计 (HTML)
  - 邮件发送服务封装
- [ ] 邮箱验证Token管理
  - 生成和存储验证token
  - Token过期管理
  - 数据库表设计
- [ ] 密码重置Token管理
  - 生成和存储重置token
  - Token一次性使用机制
- [ ] 数据库表更新
  - email_verification_tokens
  - password_reset_tokens
  - 添加avatar_url和logo_url字段

### 前端任务 (20%)
- [ ] 文件上传组件开发
  - 支持拖拽上传
  - 图片预览功能
  - 上传进度显示
- [ ] 邮箱验证相关页面
  - 验证等待页面
  - 验证成功/失败页面
  - 重发验证邮件功能

### Week 2验收标准
- [ ] 阿里云OSS文件上传功能正常工作
- [ ] 邮件发送服务正常工作
- [ ] 邮箱验证token生成和管理
- [ ] 密码重置token生成和管理
- [ ] 前端文件上传组件可用

**预计时间**: 20小时

---

## Week 3: 用户认证系统
**目标**: 完成注册登录功能，实现JWT认证和邮箱验证

### 后端任务 (70%)
- [ ] JWT认证中间件开发
- [ ] 用户注册API (`POST /api/auth/register`)
  - 密码加密 (bcrypt自动加盐)
  - 角色识别 (company/jobseeker)
  - 邮箱格式验证
  - 发送验证邮件
- [ ] 邮箱验证API (`POST /api/auth/verify-email`)
- [ ] 用户登录API (`POST /api/auth/login`)
  - bcrypt密码验证
  - JWT token生成
  - 验证邮箱已激活
- [ ] 忘记密码功能
  - `POST /api/auth/forgot-password`
  - `POST /api/auth/reset-password`
- [ ] 认证中间件和用户信息API

### 前端任务 (30%)
- [ ] 认证Context和状态管理
- [ ] 登录页面开发 (`/auth/login`)
- [ ] 注册页面开发 (`/auth/register`)
  - 角色选择 (企业/求职者)
  - 表单验证
- [ ] 邮箱验证流程
  - 验证等待页面
  - 验证结果页面
- [ ] 忘记密码流程
  - 忘记密码页面
  - 重置密码页面
- [ ] 路由守卫和Token管理

### Week 3验收标准
- [ ] 企业用户能成功注册并接收验证邮件
- [ ] 求职者用户能成功注册并接收验证邮件
- [ ] 邮箱验证流程正常工作
- [ ] 用户能成功登录并跳转到对应后台
- [ ] 忘记密码功能正常工作
- [ ] JWT认证中间件正常工作

**预计时间**: 26-30小时

---

## Week 4: 企业后台功能
**目标**: 企业用户能发布、管理职位，查看申请，并支持Logo上传

### 后端任务 (65%)
- [ ] 企业信息管理API
  - `GET/PUT /api/company/profile` - 企业信息CRUD
  - 集成Logo上传功能
- [ ] 职位管理API
  - `GET /api/company/jobs` - 获取企业职位列表
  - `POST /api/company/jobs` - 发布新职位
  - `PUT /api/company/jobs/:id` - 更新职位
  - `DELETE /api/company/jobs/:id` - 删除职位
- [ ] 申请管理API
  - `GET /api/company/applications` - 获取职位申请
  - `PUT /api/applications/:id/status` - 更新申请状态
- [ ] 数据关联和查询优化

### 前端任务 (35%)
- [ ] 企业后台布局组件
- [ ] 企业仪表盘 (`/company/dashboard`)
  - 职位数量统计
  - 申请数量统计
- [ ] 企业信息管理 (`/company/profile`)
  - 集成Logo上传组件
- [ ] 职位管理页面 (`/company/jobs`)
  - 职位列表
  - 职位编辑/删除
- [ ] 发布职位页面 (`/company/jobs/new`)
- [ ] 申请管理页面 (`/company/applications`)

### Week 4验收标准
- [ ] 企业能完成信息设置并上传Logo
- [ ] 企业能发布、编辑、删除职位
- [ ] 企业能查看和管理职位申请，确认/拒绝申请
- [ ] 所有企业后台页面正常工作
- [ ] 数据持久化正常
- [ ] Logo上传功能正常工作

**预计时间**: 15小时

---

## Week 5: 求职者功能和职位申请
**目标**: 求职者能浏览职位、申请工作、管理申请记录和进度

### 后端任务 (60%)
- [ ] 求职者信息管理API
  - `GET/PUT /api/jobseeker/profile` - 个人信息CRUD
  - 集成头像上传功能
- [ ] 职位浏览API
  - `GET /api/jobs` - 获取职位列表 (分页、筛选)
  - `GET /api/jobs/:id` - 获取职位详情
  - 职位浏览量统计
- [ ] 申请相关API
  - `POST /api/applications` - 申请职位
  - `GET /api/jobseeker/applications` - 获取申请历史
  - `PUT /api/applications/:id/progress` - 更新申请进度
- [ ] 数据统计API
  - `GET /api/stats` - 平台统计数据

### 前端任务 (40%)
- [ ] 求职者后台布局
- [ ] 求职者仪表盘 (`/jobseeker/dashboard`)
- [ ] 个人信息管理 (`/jobseeker/profile`)
  - 集成头像上传组件
- [ ] 职位浏览页面 (`/jobseeker/jobs`)
  - 职位列表
  - 搜索和筛选
  - 分页功能
- [ ] 职位详情页面 (`/jobseeker/jobs/:id`)
- [ ] 申请记录页面 (`/jobseeker/applications`)
- [ ] 申请进度管理页面
- [ ] 申请状态追踪组件

### Week 5验收标准
- [ ] 求职者能完善个人信息并上传头像
- [ ] 求职者能浏览所有职位
- [ ] 求职者能申请职位
- [ ] 求职者能查看申请历史和状态
- [ ] 申请进度管理功能正常(中期交付/完成交付)
- [ ] 职位搜索和筛选功能正常
- [ ] 申请流程完整无误

**预计时间**: 20小时

---

## Week 6: 管理员后台功能
**目标**: 完成管理员后台，实现用户管理和申请进度监控

### 后端任务 (70%)
- [ ] 管理员认证系统
  - `POST /api/admin/login` - 管理员登录
  - 管理员角色权限验证
- [ ] 求职者管理API
  - `GET /api/admin/jobseekers` - 获取求职者列表
  - `GET /api/admin/jobseekers/:id` - 获取求职者详情
- [ ] 企业管理API
  - `GET /api/admin/companies` - 获取企业列表
  - `GET /api/admin/companies/:id` - 获取企业详情
  - `PUT /api/admin/companies/:id/verify` - 企业认证状态管理
- [ ] 申请进度管理API
  - `GET /api/admin/applications` - 获取所有申请记录
  - `GET /api/admin/applications/:id` - 获取申请详情
- [ ] 数据报表API
  - `GET /api/admin/dashboard` - 管理员仪表盘数据
  - `GET /api/admin/reports` - 获取数据报表

### 前端任务 (30%)
- [ ] 管理员后台布局组件
- [ ] 管理员登录页面 (`/admin/login`)
- [ ] 管理员仪表盘 (`/admin/dashboard`)
  - 平台整体数据统计
  - 数据可视化图表
- [ ] 求职者管理页面 (`/admin/jobseekers`)
  - 求职者列表和搜索
  - 求职者详情查看
- [ ] 企业管理页面 (`/admin/companies`)
  - 企业列表和搜索
  - 企业认证管理
- [ ] 申请进度管理页面 (`/admin/applications`)
  - 申请列表和状态筛选
  - 申请进度跟踪
- [ ] 数据报表页面 (`/admin/reports`)

### Week 6验收标准
- [ ] 管理员能成功登录并访问后台
- [ ] 管理员能查看所有求职者和企业信息
- [ ] 管理员能监控所有申请进度
- [ ] 管理员能查看平台数据报表
- [ ] 企业认证功能正常工作
- [ ] 所有管理员后台页面正常工作

**预计时间**: 20小时

---

## Week 7: 官网首页和项目完善
**目标**: 完成官网首页，系统集成测试，部署准备

### 前端任务 (60%)
- [ ] 官网首页开发 (`/`)
  - Hero区域设计
  - 平台介绍和特色展示
  - 用户注册入口
  - 实时统计数据展示
- [ ] 响应式设计优化
- [ ] 用户体验优化
  - 加载状态
  - 错误提示
  - 成功反馈
- [ ] 页面SEO优化

### 后端任务 (20%)
- [ ] API接口性能优化
- [ ] 数据验证完善
- [ ] 错误处理统一
- [ ] 日志记录完善

### 集成和部署 (20%)
- [ ] 前后端完整集成测试
- [ ] 用户流程端到端测试
  - 注册(邮箱验证) → 登录 → 发布职位 → 申请职位 → 申请进度管理
- [ ] 管理员流程测试
- [ ] 数据库优化和索引
- [ ] 环境配置完善
- [ ] 服务器部署+https签名认证
- [ ] 部署准备

### Week 7验收标准
- [ ] 官网首页完整美观
- [ ] 整个用户流程顺畅无问题(包括管理员流程)
- [ ] 所有功能都经过测试
- [ ] 申请状态流转完整可用
- [ ] 性能满足基本要求
- [ ] 项目可以正常部署运行

**预计时间**: 20小时