# API 设计规范

## 概述

gg-admin 的 API 遵循 RESTful 风格，统一使用 JSON 格式进行数据交换。

## 基础 URL

```
http://localhost:8010
```

## 认证

使用 JWT Bearer Token 进行认证：

```
Authorization: Bearer <access_token>
```

### 获取 Token

```
POST /authHub/login
Content-Type: application/json

{
    "username": "admin",
    "password": "password"
}
```

响应：

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "accessToken": "eyJhbGciOiJIUzI1NiIs...",
        "accessExpire": 86400
    }
}
```

## 统一响应格式

### 成功响应

```json
{
    "code": 0,
    "msg": "success",
    "data": {}
}
```

### 错误响应

```json
{
    "code": 10001,
    "msg": "用户名或密码错误",
    "data": null
}
```

### 分页响应

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "list": [],
        "total": 100,
        "page": 1,
        "pageSize": 10
    }
}
```

## 常见错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 10001 | 用户名或密码错误 |
| 10002 | 用户已被禁用 |
| 10003 | Token 已过期 |
| 10004 | Token 无效 |
| 10005 | 无权限访问 |
| 10006 | 租户不存在或已停用 |
| 20001 | 参数错误 |
| 50000 | 服务器内部错误 |

## API 端点示例

所有 API 使用 POST 方法，路径以 `/admin-api` 为前缀。

### 用户管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /admin-api/sys/user/list | 用户列表（分页） |
| POST | /admin-api/sys/user/create | 创建用户 |
| POST | /admin-api/sys/user/update | 更新用户 |
| POST | /admin-api/sys/user/delete | 删除用户 |
| POST | /admin-api/sys/user/get | 获取用户详情 |
| POST | /admin-api/sys/user/resetPassword | 重置密码 |

### 角色管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /admin-api/sys/role/list | 角色列表 |
| POST | /admin-api/sys/role/create | 创建角色 |
| POST | /admin-api/sys/role/update | 更新角色 |
| POST | /admin-api/sys/role/delete | 删除角色 |
| POST | /admin-api/sys/roleApi/setRoleApi | 分配 API 权限 |
| POST | /admin-api/sys/roleBtn/setRoleBtn | 分配按钮权限 |

### 菜单管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /admin-api/superAdmin/menu/list | 菜单列表 |
| POST | /admin-api/superAdmin/menu/create | 创建菜单 |
| POST | /admin-api/superAdmin/menu/update | 更新菜单 |
| POST | /admin-api/superAdmin/menu/delete | 删除菜单 |

## 请求规范

- 所有请求和响应使用 `application/json`
- 时间字段使用 ISO 8601 格式
- 分页参数：`page`（页码，从 1 开始）、`pageSize`（每页条数）
- 排序参数：`orderBy`（排序字段）、`orderType`（asc/desc）
