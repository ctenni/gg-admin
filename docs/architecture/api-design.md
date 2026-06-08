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

### 用户管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /sys/user/list | 用户列表（分页） |
| POST | /sys/user | 创建用户 |
| PUT | /sys/user/:id | 更新用户 |
| DELETE | /sys/user/:id | 删除用户 |
| PUT | /sys/user/:id/reset-pwd | 重置密码 |

### 角色管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /sys/role/list | 角色列表 |
| POST | /sys/role | 创建角色 |
| PUT | /sys/role/:id | 更新角色 |
| DELETE | /sys/role/:id | 删除角色 |
| POST | /sys/role/:id/menus | 分配菜单 |
| POST | /sys/role/:id/apis | 分配 API |

### 菜单管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /sys/menu/tree | 菜单树 |
| POST | /sys/menu | 创建菜单 |
| PUT | /sys/menu/:id | 更新菜单 |
| DELETE | /sys/menu/:id | 删除菜单 |

## 请求规范

- 所有请求和响应使用 `application/json`
- 时间字段使用 ISO 8601 格式
- 分页参数：`page`（页码，从 1 开始）、`pageSize`（每页条数）
- 排序参数：`orderBy`（排序字段）、`orderType`（asc/desc）
