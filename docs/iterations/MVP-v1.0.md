# MVP v1.0 功能设计文档

## 版本信息
- **版本**: MVP v1.0
- **目标**: 验证核心业务价值 - 企业发布职位，求职者浏览申请
- **预计开发周期**: 3周
- **发布时间**: [待定]

## 核心价值主张
帮助企业（特别是需要博士人才的企业）快速发布招聘信息，让求职者（特别是博士）能够便捷地浏览和申请合适的职位。

## MVP功能范围

### ✅ 包含功能

#### 1. 用户认证系统
**目标**: 让用户能够安全地登录系统
- **用户注册**
  - 企业用户注册：企业名称、联系人、邮箱、密码
  - 求职者注册：姓名、邮箱、密码、学历层次
  - 角色自动识别（企业/求职者）
  - 注册需要邮箱验证激活账户
- **用户登录**
  - 邮箱 + 密码登录
  - JWT Token认证
  - 登录后根据角色跳转到对应后台
  - 密码使用bcrypt算法存储（自动加盐+哈希）
- **邮箱验证流程**
  - 注册后发送验证邮件
  - 点击邮件链接激活账户
  - 支持重发验证邮件
- **忘记密码功能**
  - 通过邮箱重置密码
  - 发送重置密码邮件
  - Token验证和密码重置

#### 2. 企业后台核心功能
**目标**: 企业能够轻松发布和管理招聘信息
- **企业基本信息**
  - 企业名称、简介、联系方式
  - 支持企业Logo上传（阿里云OSS）
- **职位发布管理**
  - 发布新职位：职位名称、描述、要求、薪资范围、工作地点
  - 编辑已发布职位
  - 职位上线/下线状态管理
  - 查看职位浏览量和申请数量
- **申请管理**
  - 查看职位申请列表
  - 查看求职者基本信息
  - 申请状态管理（待处理/已查看/已拒绝）

#### 3. 求职者后台核心功能
**目标**: 求职者能够便捷浏览职位并申请
- **个人基本信息**
  - 姓名、联系方式、教育背景
  - 简单的个人简介
  - 支持头像上传（阿里云OSS）
- **职位浏览**
  - 查看所有已发布职位
  - 职位详情页面
  - 简单的筛选功能（按地区、职位类型）
- **申请管理**
  - 一键申请职位
  - 查看申请历史和状态
  - 申请时提交简单的求职意向

#### 4. 管理员后台
**目标**: 管理员能够管理平台用户和监控业务进度
- **管理员认证**
  - 独立的管理员登录系统
  - 基于角色的权限管理
- **求职者管理**
  - 查看所有求职者列表和详情
  - 求职者数据统计和分析
  - 求职者注册趋势分析
- **企业管理**
  - 查看所有企业列表和详情
  - 企业认证状态管理
  - 企业数据统计和分析
- **职位申请进度管理**
  - 查看所有申请记录和状态
  - 申请进度跟踪和统计
  - 申请状态流转监控
- **数据报表**
  - 平台整体数据统计
  - 求职成功率分析
  - 职位发布和申请趋势

#### 5. 官网首页
**目标**: 吸引用户了解平台并注册使用
- **平台介绍**
  - 价值主张：专业的博士人才招聘平台
  - 核心功能展示
- **用户入口**
  - 企业用户/求职者注册按钮
  - 登录入口
- **数据展示**
  - 实时统计数据：平台职位总数、注册企业数量、注册求职者数量
  - 数据每次页面加载时从数据库查询获取
  - 简单的数据可视化展示

### ❌ 暂不包含功能（留到后续版本）

#### 管理功能
- 管理员后台
- 企业认证审核
- 内容审核机制

#### 高级功能
- 搜索推荐算法
- 职位智能匹配
- 详细的简历系统
- 面试安排系统
- 消息通知系统

#### 增强功能
- 社交登录（微信、GitHub等）
- 高级数据统计分析和图表
- 求职者申请进度跟踪功能

## 数据模型设计

### 用户表 (users)
```sql
- id (主键)
- email (邮箱，唯一索引)
- password_hash (bcrypt哈希值，包含salt)
- role (角色: company/jobseeker/admin)
- email_verified (邮箱验证状态)
- email_verified_at (邮箱验证时间)
- login_attempts (登录尝试次数，防暴力破解)
- last_login_at (最后登录时间)
- created_at, updated_at
```

### 企业信息表 (companies)
```sql
- id (主键)
- user_id (外键关联users)
- name (企业名称)
- description (企业简介)
- contact_person (联系人)
- contact_phone (联系电话)
- logo_url (企业Logo链接)
- created_at, updated_at
```

### 求职者信息表 (jobseekers)
```sql
- id (主键)
- user_id (外键关联users)
- name (姓名)
- phone (联系电话)
- education_level (学历层次)
- bio (个人简介)
- avatar_url (头像链接)
- created_at, updated_at
```

### 职位信息表 (jobs)
```sql
- id (主键)
- company_id (外键关联companies)
- title (职位标题)
- description (职位描述)
- requirements (职位要求)
- salary_min, salary_max (薪资范围)
- location (工作地点)
- status (状态: active/inactive)
- view_count (浏览次数)
- created_at, updated_at
```

### 申请记录表 (applications)
```sql
- id (主键)
- job_id (外键关联jobs)
- jobseeker_id (外键关联jobseekers)
- status (状态: pending/confirmed/mid_delivery/completed/rejected)
- message (求职意向)
- applied_at (申请时间)
- confirmed_at (企业确认时间)
- mid_delivery_at (中期交付时间)
- completed_at (完成交付时间)
- rejected_at (拒绝时间)
- rejection_reason (拒绝原因)
- progress_notes (进度备注)
```

### 管理员表 (admins)
```sql
- id (主键)
- user_id (外键关联users)
- name (管理员姓名)
- permissions (权限列表，JSON格式)
- created_at, updated_at
```

### 邮件验证token表 (email_verification_tokens)
```sql
- id (主键)
- user_id (外键关联users)
- token (UUID验证token)
- expires_at (过期时间)
- created_at
```

### 密码重置token表 (password_reset_tokens)
```sql
- id (主键)
- user_id (外键关联users)
- token (UUID重置token)
- expires_at (过期时间，15分钟)
- used (是否已使用)
- created_at
```

## API接口设计

### 认证相关
- `POST /api/auth/register` - 用户注册
- `POST /api/auth/verify-email` - 邮箱验证
- `POST /api/auth/resend-verification` - 重发验证邮件
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/forgot-password` - 发送重置密码邮件
- `POST /api/auth/reset-password` - 重置密码
- `POST /api/auth/logout` - 用户登出

### 企业相关
- `GET /api/company/profile` - 获取企业信息
- `PUT /api/company/profile` - 更新企业信息
- `POST /api/company/upload-logo` - 上传企业Logo
- `GET /api/company/jobs` - 获取企业发布的职位
- `POST /api/company/jobs` - 发布新职位
- `PUT /api/company/jobs/:id` - 更新职位信息
- `GET /api/company/applications` - 获取职位申请
- `PUT /api/applications/:id/confirm` - 确认申请(企业操作)
- `PUT /api/applications/:id/reject` - 拒绝申请(企业操作)

### 求职者相关
- `GET /api/jobseeker/profile` - 获取个人信息
- `PUT /api/jobseeker/profile` - 更新个人信息
- `POST /api/jobseeker/upload-avatar` - 上传头像
- `GET /api/jobs` - 获取职位列表
- `GET /api/jobs/:id` - 获取职位详情
- `POST /api/applications` - 申请职位
- `GET /api/jobseeker/applications` - 获取申请历史
- `PUT /api/applications/:id/progress` - 更新申请进度(中期交付/完成交付)

### 管理员相关
- `POST /api/admin/login` - 管理员登录
- `GET /api/admin/dashboard` - 管理员仪表盘数据
- `GET /api/admin/jobseekers` - 获取求职者列表
- `GET /api/admin/jobseekers/:id` - 获取求职者详情
- `GET /api/admin/companies` - 获取企业列表
- `GET /api/admin/companies/:id` - 获取企业详情
- `PUT /api/admin/companies/:id/verify` - 企业认证状态管理
- `GET /api/admin/applications` - 获取所有申请记录
- `GET /api/admin/applications/:id` - 获取申请详情
- `GET /api/admin/reports` - 获取数据报表

### 公共接口
- `GET /api/stats` - 获取平台统计数据（职位数量、企业数量、求职者数量）

## 前端页面结构

### 官网首页 (`/`)
- Header导航栏（登录、注册按钮）
- Hero区域（平台介绍、注册入口）
- 功能特性展示
- 平台数据统计
- Footer

### 认证页面
- `/auth/login` - 登录页面
- `/auth/register` - 注册页面（角色选择）

### 企业后台 (`/company/*`)
- `/company/dashboard` - 企业仪表盘
- `/company/profile` - 企业信息管理
- `/company/jobs` - 职位管理
- `/company/jobs/new` - 发布新职位
- `/company/applications` - 申请管理

### 求职者后台 (`/jobseeker/*`)
- `/jobseeker/dashboard` - 求职者仪表盘
- `/jobseeker/profile` - 个人信息管理
- `/jobseeker/jobs` - 职位浏览
- `/jobseeker/applications` - 申请记录
- `/jobseeker/applications/:id/progress` - 申请进度管理

### 管理员后台 (`/admin/*`)
- `/admin/login` - 管理员登录
- `/admin/dashboard` - 管理员仪表盘
- `/admin/jobseekers` - 求职者管理
- `/admin/jobseekers/:id` - 求职者详情
- `/admin/companies` - 企业管理
- `/admin/companies/:id` - 企业详情
- `/admin/applications` - 申请进度管理
- `/admin/applications/:id` - 申请详情
- `/admin/reports` - 数据报表

## 技术实现要点

### 后端技术栈
- **框架**: Go + Fiber
- **数据库**: SQLite（MVP阶段，便于快速开发）
- **ORM**: XORM
- **认证**: JWT Token + bcrypt密码哈希
- **安全**: 
  - bcrypt自动加盐密码存储
  - JWT Token过期时间24小时
  - API速率限制
  - CORS配置
- **配置**: 环境变量管理

### 前端技术栈
- **框架**: Next.js 14 (App Router)
- **语言**: TypeScript
- **样式**: Tailwind CSS
- **状态管理**: React内置状态 + Context API
- **HTTP客户端**: fetch API封装
- **Node.js**: v24.3.0（本机版本）

### 部署方案
- **开发环境**: 本地开发
- **数据库**: SQLite文件
- **后期**: Docker容器化

## 验收标准

### 功能验收
- [ ] 企业用户能够注册(邮箱验证)、登录并发布职位
- [ ] 求职者能够注册(邮箱验证)、登录并浏览、申请职位
- [ ] 企业能够查看和管理职位申请，确认/拒绝申请
- [ ] 求职者能够上传头像，企业能够上传Logo
- [ ] 申请状态流转正常：pending→confirmed→mid_delivery→completed
- [ ] 管理员能够登录并查看所有用户和申请进度
- [ ] 邮箱验证和忘记密码功能正常工作
- [ ] 官网首页正确展示平台信息和统计数据

### 技术验收
- [ ] 所有API接口响应时间 < 500ms
- [ ] 前端页面加载时间 < 2s
- [ ] 移动端响应式适配
- [ ] 基本的错误处理和用户反馈

### 业务验收
- [ ] 完整的用户注册(邮箱验证)-发布职位-申请职位-申请进度流程
- [ ] 数据正确性（职位、申请记录、状态流转等）
- [ ] 管理员能够监控平台整体运营情况
- [ ] 用户体验流畅，无明显操作障碍

## 风险和限制

### 技术风险
- SQLite在并发访问时的性能限制
- JWT Token的安全性（暂无刷新机制）
- 前端状态管理可能在功能扩展时变复杂

### 业务风险
- 缺少内容审核可能产生垃圾信息
- 没有企业认证机制，可能存在虚假企业
- 简化的申请流程可能不满足复杂招聘需求

### 缓解方案
- 后续版本快速迭代解决技术债务
- 收集用户反馈，优先解决核心痛点
- 保持代码结构清晰，便于重构

## 后续迭代计划

### v1.1 (MVP后1-2周)
- 基础的内容审核
- 性能优化和缓存
- 数据统计显示优化

### v1.2 (MVP后4周)
- 企业认证流程
- 高级搜索筛选
- 求职者申请进度跟踪功能

### v2.0 (MVP后8周)
- 智能推荐系统
- 面试安排功能
- 高级数据统计分析和图表
- 消息通知系统

---

**文档维护**: 本文档应在每次功能变更时及时更新，确保开发团队对MVP范围有一致理解。