# 数据库设计

## 概述

gg-admin 使用 MySQL 作为主数据库，通过 GORM ORM 进行数据操作。所有表以 `sys_` 前缀命名。

## ER 图

```mermaid
erDiagram
    sys_tenant ||--o{ sys_user : "拥有"
    sys_tenant ||--o{ sys_role : "拥有"
    sys_tenant ||--o{ sys_menu : "拥有"
    sys_user ||--o{ sys_user_role : "关联"
    sys_role ||--o{ sys_user_role : "关联"
    sys_role ||--o{ sys_role_menu : "关联"
    sys_role ||--o{ sys_role_btn : "关联"
    sys_role ||--o{ sys_role_api : "关联"
    sys_menu ||--o{ sys_role_menu : "关联"
    sys_menu ||--o{ sys_menu_btn : "拥有"
    sys_menu_btn ||--o{ sys_role_btn : "关联"
    sys_api ||--o{ sys_role_api : "关联"

    sys_tenant {
        int id PK
        string name "租户名称"
        string code "租户编码（唯一）"
        int status "状态 1-启用 2-停用"
        datetime created_at
        datetime updated_at
    }

    sys_user {
        int id PK
        int tenant_id FK "租户 ID"
        string username "用户名"
        string password "密码（bcrypt）"
        string phone "手机号"
        int status "状态"
        datetime created_at
        datetime updated_at
    }

    sys_role {
        int id PK
        int tenant_id FK "租户 ID"
        string name "角色名称"
        string code "角色编码"
        int status "状态"
        datetime created_at
        datetime updated_at
    }

    sys_menu {
        int id PK
        int tenant_id FK "租户 ID"
        int parent_id "父菜单 ID"
        string name "菜单名称"
        string path "路由路径"
        string icon "图标"
        int sort "排序"
        datetime created_at
        datetime updated_at
    }

    sys_api {
        int id PK
        int parent_id "父 API ID"
        string name "API 名称"
        string path "API 路径"
        string method "请求方法"
        datetime created_at
        datetime updated_at
    }
```

## 核心表说明

### sys_tenant（租户表）

多租户架构的核心表。每个租户拥有独立的用户、角色、菜单数据。租户间通过 `tenant_id` 实现数据隔离。

### sys_user（用户表）

系统用户表。密码使用 bcrypt 加密存储。每个用户属于一个租户。

### sys_role（角色表）

角色表。角色与租户绑定，支持 API 级 + 菜单级 + 按钮级权限控制。

### sys_menu（菜单表）

树形菜单结构，通过 `parent_id` 实现父子关系。支持租户级菜单分配。

### sys_api（API 表）

API 接口表，用于 Casbin 权限策略。支持父子 API 分组。

## 关联表说明

| 表名 | 说明 | 关联关系 |
|------|------|---------|
| sys_user_role | 用户-角色关联 | 多对多 |
| sys_role_menu | 角色-菜单关联 | 多对多 |
| sys_role_btn | 角色-按钮关联 | 多对多 |
| sys_role_api | 角色-API 关联 | 多对多 |
| sys_menu_btn | 菜单-按钮关联 | 一对多 |
| casbin_rule | Casbin 权限规则 | 策略存储 |
