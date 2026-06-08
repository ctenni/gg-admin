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

### 4. Start All Services with Docker Compose

```bash
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

> **Note**: `docker-compose-docker.yaml` includes the full service orchestration. For middleware only (MySQL/Redis/Etcd), use a simplified configuration.

### 5. Build Custom Images

```bash
docker-compose -f deploy/docker/docker-compose-docker.yaml build
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

### 5. Access

API gateway runs at `http://localhost:8010`
