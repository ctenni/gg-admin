# Docker Deployment Guide

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+

## Quick Start

### 1. Configure Environment Variables

```bash
cp .env.example .env
# Edit .env with your actual database/Redis/Etcd connection info
```

### 2. Start Middleware

Start MySQL + Redis + Etcd with Docker Compose:

```bash
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

### 3. Initialize Database

```bash
mysql -u root -p < deploy/db/init/db-create.sql
```

### 4. Start Services

Start RPC services in order:

```bash
cd rpc/sys && go run sys.go -f etc/sys.yaml
cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml
cd rpc/authHub && go run authHub.go -f etc/authHub.yaml
cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml
cd api/admin && go run admin.go -f etc/api-admin.yaml
```

### 5. Access

API gateway runs at `http://localhost:8010`
