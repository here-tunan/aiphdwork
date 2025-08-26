# 项目文档管理

## 文档结构说明

### 📂 iterations/ 
功能迭代文档，记录每个版本的功能设计和实现计划
- `MVP-v1.0.md` - 第一版MVP功能详细设计
- `v1.1.md` - 后续版本功能规划
- `v2.0.md` - 主要功能版本规划

### 📂 requirements/
需求分析和用户故事文档
- `user-stories.md` - 用户故事和使用场景
- `business-requirements.md` - 业务需求分析
- `technical-requirements.md` - 技术需求和约束

### 📂 design/
设计文档，包含架构设计、UI设计等
- `system-architecture.md` - 系统架构设计
- `database-design.md` - 数据库设计文档
- `ui-mockups/` - 界面设计稿

### 📂 api/
API接口文档
- `api-v1.md` - API接口规范文档
- `swagger.yml` - Swagger API文档

## 文档使用规范

### 1. 版本管理
- 每个迭代版本都要有对应的功能设计文档
- 文档命名格式：`MVP-v1.0.md`、`v1.1.md`、`v2.0.md`
- 重大功能变更需要更新对应的设计文档

### 2. 评审流程
1. **功能设计阶段**：创建功能设计文档，团队评审确认
2. **开发前**：确认技术实现方案，更新设计文档
3. **开发完成**：更新文档标记完成状态，记录实际实现差异

### 3. 文档更新责任
- **产品功能**：产品负责人负责功能设计文档
- **技术设计**：技术负责人负责架构和API文档
- **实现记录**：开发人员负责实现过程中的文档更新

## 当前迭代状态

### 🎯 MVP v1.0 (进行中)
**状态**: 功能设计完成，等待开发
**文档**: `iterations/MVP-v1.0.md`
**核心功能**: 
- 用户认证系统
- 企业发布职位
- 求职者浏览申请
- 官网首页

### 📋 待规划版本
- **v1.1**: 增强功能（文件上传、邮件通知）
- **v1.2**: 管理功能（管理员后台、企业认证）
- **v2.0**: 高级功能（智能推荐、数据分析）

## 快速导航

### 开发者
- 开始开发前先阅读 [`iterations/MVP-v1.0.md`](./iterations/MVP-v1.0.md)
- API接口规范查看 [`api/api-v1.md`](./api/)
- 数据库设计查看 [`design/database-design.md`](./design/)

### 产品经理
- 功能规划查看 [`iterations/`](./iterations/) 目录
- 用户需求分析查看 [`requirements/`](./requirements/) 目录

### 设计师
- 界面设计规范查看 [`design/ui-mockups/`](./design/ui-mockups/)
- 系统架构查看 [`design/system-architecture.md`](./design/)

---

📝 **文档维护说明**: 本文档结构会随着项目发展不断完善，请及时更新和同步。