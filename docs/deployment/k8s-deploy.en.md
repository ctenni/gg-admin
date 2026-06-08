# Kubernetes Deployment Guide

## Prerequisites

- Kubernetes 1.20+
- kubectl configured

## Deployment Steps

### 1. Create Namespace

```bash
kubectl create namespace gg-admin
```

### 2. Deploy MySQL

```bash
kubectl apply -f deploy/k8s/yaml/mysql.yaml -n gg-admin
```

### 3. Deploy Redis

```bash
kubectl apply -f deploy/k8s/yaml/redis.yaml -n gg-admin
```

### 4. Deploy RPC Services

```bash
kubectl apply -f deploy/k8s/yaml/rpc-sys.yaml -n gg-admin
kubectl apply -f deploy/k8s/yaml/rpc-super-admin.yaml -n gg-admin
kubectl apply -f deploy/k8s/yaml/rpc-auth-hub.yaml -n gg-admin
kubectl apply -f deploy/k8s/yaml/rpc-k8s-api.yaml -n gg-admin
```

### 5. Deploy API Gateway

```bash
kubectl apply -f deploy/k8s/yaml/api-admin.yaml -n gg-admin
```

### 6. Verify Deployment

```bash
kubectl get pods -n gg-admin
kubectl get svc -n gg-admin
```
