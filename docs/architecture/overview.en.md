# System Architecture Overview

## Architecture

gg-admin uses a microservices architecture with three layers:

```mermaid
graph TB
    subgraph "Frontend"
        Web[Admin Web]
        MP[WeChat Mini Program]
    end

    subgraph "API Gateway"
        Admin[api-admin :8010]
    end

    subgraph "RPC Services"
        Auth[ authHub :7030 ]
        Sys[ sys :7010 ]
        SA[ superAdmin :7020 ]
        K8s[ k8sApi :7040 ]
    end

    subgraph "Infrastructure"
        Etcd[(Etcd)]
        MySQL[(MySQL)]
        Redis[(Redis)]
        MinIO[(MinIO)]
        RabbitMQ[(RabbitMQ)]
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

## Modules

| Module | Service | Responsibility |
|--------|---------|---------------|
| API Gateway | api-admin | HTTP entry, routing, middleware |
| Auth Center | rpc-authHub | Login, Casbin auth, WeChat login |
| System Mgmt | rpc-sys | User/Role/Menu CRUD |
| Super Admin | rpc-superAdmin | Tenant, super admin menu/API |
| K8s API | rpc-k8sApi | Kubernetes Pod management |
```
