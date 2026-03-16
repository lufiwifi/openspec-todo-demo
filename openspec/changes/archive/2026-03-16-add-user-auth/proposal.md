# Proposal: Add User Authentication System

## Status
- **State**: Draft
- **Created**: 2026-03-16
- **Author**: lufiwifi

## Summary
为现有的 Todo List API 添加用户认证系统，实现用户注册、登录、JWT Token 验证等功能，确保每个用户只能访问自己的待办事项。

## Motivation
当前 Todo API 是一个公开的接口，任何人都可以访问和修改所有数据。为了支持多用户场景和数据隔离，需要添加用户认证系统。

## Goals
1. 实现用户注册和登录接口
2. 使用 JWT 进行身份验证
3. 密码使用 bcrypt 加密存储
4. 每个用户只能访问自己的待办事项
5. 提供 Token 刷新机制

## Non-Goals
- 第三方 OAuth 登录（如 GitHub、Google）
- 密码找回/重置功能
- 用户角色权限系统（RBAC）
- 邮箱验证

## Success Criteria
- [ ] 用户可以成功注册账号
- [ ] 用户可以成功登录并获取 JWT Token
- [ ] 受保护接口需要有效 Token 才能访问
- [ ] 用户只能看到自己的待办事项
- [ ] Token 过期后需要重新登录

## Related
- 现有 Todo API 代码: `/server/`
- OpenAPI 规范: `/todo-api.yaml`
