# Kubernetes 部署指南

## 前置条件

- Kubernetes 1.20+
- kubectl 已配置

## 部署步骤

### 1. 创建命名空间

```bash
kubectl create namespace gg-admin
```

### 2. 部署 MySQL

```bash
kubectl apply -f deploy/k8s/yaml/mysql.yaml -n gg-admin
```

### 3. 部署 Redis

```bash
kubectl apply -f deploy/k8s/yaml/redis.yaml -n gg-admin
```

### 4. 部署 RPC 服务

```bash
# 部署系统管理服务
kubectl apply -f deploy/k8s/yaml/rpc-sys.yaml -n gg-admin

# 部署超管服务
kubectl apply -f deploy/k8s/yaml/rpc-super-admin.yaml -n gg-admin

# 部署认证中心
kubectl apply -f deploy/k8s/yaml/rpc-auth-hub.yaml -n gg-admin

# 部署 K8s API 服务
kubectl apply -f deploy/k8s/yaml/rpc-k8s-api.yaml -n gg-admin
```

### 5. 部署 API 网关

```bash
kubectl apply -f deploy/k8s/yaml/api-admin.yaml -n gg-admin
```

### 6. 验证部署

```bash
kubectl get pods -n gg-admin
kubectl get svc -n gg-admin
```

## 配置说明

所有服务的配置通过 ConfigMap 管理，敏感信息通过 Secret 注入。部署前需修改以下配置：

- `deploy/k8s/yaml/*.yaml` 中的镜像地址
- ConfigMap 中的数据库连接信息
- Secret 中的密码

## 扩缩容

```bash
# 扩缩 API 网关
kubectl scale deployment api-admin --replicas=3 -n gg-admin
```
