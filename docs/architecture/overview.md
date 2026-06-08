# 系统架构概览

## 整体架构

gg-admin 采用微服务架构，分为三层：

```mermaid
graph TB
    subgraph "前端"
        Web[管理后台 Web]
        MP[微信小程序]
    end

    subgraph "API 网关层"
        Admin[api-admin :8010]
    end

    subgraph "RPC 服务层"
        Auth[ authHub :7030<br/>认证中心 ]
        Sys[ sys :7010<br/>系统管理 ]
        SA[ superAdmin :7020<br/>超管服务 ]
        K8s[ k8sApi :7040<br/>K8s API ]
    end

    subgraph "基础设施"
        Etcd[(Etcd<br/>服务发现)]
        MySQL[(MySQL<br/>主数据库)]
        Redis[(Redis<br/>缓存)]
        MinIO[(MinIO<br/>对象存储)]
        RabbitMQ[(RabbitMQ<br/>消息队列)]
    end

    Web --> Admin
    MP --> Auth
    Admin --> Auth
    Admin --> Sys
    Admin --> SA
    Admin --> K8s
    Auth --> Etcd
    Auth --> MySQL
    Auth --> Redis
    Sys --> MySQL
    Sys --> Redis
    SA --> MySQL
    SA --> Redis
    K8s --> Etcd
    Admin --> MinIO
```

## 模块划分

| 模块 | 服务 | 职责 |
|------|------|------|
| API 网关 | api-admin | HTTP 入口，路由分发，中间件（JWT/RBAC/租户/日志） |
| 认证中心 | rpc-authHub | 登录/注册，Casbin 权限校验，微信小程序登录 |
| 系统管理 | rpc-sys | 用户/角色/菜单/操作日志 CRUD |
| 超管服务 | rpc-superAdmin | 租户管理，超管级菜单/API 管理 |
| K8s API | rpc-k8sApi | Kubernetes 命名空间级别 Pod 管理 |

## 数据流

### 请求处理流程

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant Gateway as API 网关
    participant Middleware as 中间件链
    participant Logic as 业务逻辑
    participant RPC as RPC 服务
    participant DB as 数据库

    Client->>Gateway: HTTP 请求
    Gateway->>Middleware: JWT 鉴权
    Middleware->>Middleware: RBAC 权限校验
    Middleware->>Middleware: 租户隔离
    Middleware->>Middleware: 操作日志
    Middleware->>Logic: 业务处理
    Logic->>RPC: gRPC 调用
    RPC->>DB: 数据操作
    DB-->>RPC: 返回数据
    RPC-->>Logic: 返回结果
    Logic-->>Middleware: 响应数据
    Middleware-->>Gateway: 统一响应格式
    Gateway-->>Client: HTTP 响应
```

## 服务发现

所有 RPC 服务通过 Etcd 注册与发现：

```mermaid
graph LR
    A[api-admin] -->|服务发现| B[(Etcd)]
    C[rpc-sys] -->|注册| B
    D[rpc-authHub] -->|注册| B
    E[rpc-superAdmin] -->|注册| B
    F[rpc-k8sApi] -->|注册| B
```

## 错误处理

使用三码一体错误码体系：

- **HTTP 状态码**：表示请求结果（200/400/401/403/500）
- **业务码**：表示具体错误类型（10001/10002...）
- **错误信息**：人类可读的错误描述

统一响应格式：

```json
{
    "code": 0,
    "msg": "success",
    "data": {}
}
```
