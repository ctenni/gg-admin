# API Design Specification

## Overview

gg-admin APIs follow RESTful conventions with JSON data exchange.

## Base URL

```
http://localhost:8010
```

## Authentication

JWT Bearer Token authentication:

```
Authorization: Bearer <access_token>
```

## Response Format

### Success

```json
{
    "code": 0,
    "msg": "success",
    "data": {}
}
```

### Error

```json
{
    "code": 10001,
    "msg": "Invalid username or password",
    "data": null
}
```

### Pagination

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

## Common Error Codes

| Code | Description |
|------|-------------|
| 0 | Success |
| 10001 | Invalid credentials |
| 10002 | User disabled |
| 10003 | Token expired |
| 10004 | Invalid token |
| 10005 | Permission denied |
| 50000 | Internal error |
