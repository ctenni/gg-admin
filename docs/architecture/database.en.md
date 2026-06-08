# Database Design

## Overview

gg-admin uses MySQL as the primary database with GORM ORM. All tables are prefixed with `sys_`.

## Core Tables

### sys_tenant

Core table for multi-tenant architecture. Each tenant has isolated users, roles, and menus.

### sys_user

System user table. Passwords are stored with bcrypt encryption.

### sys_role

Role table with API-level, menu-level, and button-level permission control.

### sys_menu

Tree-structured menu via `parent_id`. Supports tenant-level menu assignment.

### sys_api

API interface table for Casbin policy. Supports parent-child API grouping.

## Relationship Tables

| Table | Description | Relationship |
|-------|-------------|-------------|
| sys_user_role | User-Role | Many-to-Many |
| sys_role_menu | Role-Menu | Many-to-Many |
| sys_role_btn | Role-Button | Many-to-Many |
| sys_role_api | Role-API | Many-to-Many |
| sys_menu_btn | Menu-Button | One-to-Many |
| casbin_rule | Casbin policy | Policy storage |
