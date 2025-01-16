/*
 Navicat Premium Data Transfer

 Source Server         : 192.168.8.10-159
 Source Server Type    : MySQL
 Source Server Version : 80200
 Source Host           : 192.168.8.10:3306
 Source Schema         : gg_admin

 Target Server Type    : MySQL
 Target Server Version : 80200
 File Encoding         : 65001

 Date: 15/12/2024 01:06:38
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for casbin_rule
-- ----------------------------
DROP TABLE IF EXISTS `casbin_rule`;
CREATE TABLE `casbin_rule`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at` datetime(3) NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `ptype` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `v0` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `v1` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `v2` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `v3` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `v4` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `v5` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `casbin_unique_index`(`ptype` ASC, `v0` ASC, `v1` ASC, `v2` ASC, `v3` ASC, `v4` ASC, `v5` ASC) USING BTREE,
  UNIQUE INDEX `idx_casbin_rule`(`ptype` ASC, `v0` ASC, `v1` ASC, `v2` ASC, `v3` ASC, `v4` ASC, `v5` ASC) USING BTREE,
  INDEX `idx_casbin_rule_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 59 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'casbin_rule 规则表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of casbin_rule
-- ----------------------------
INSERT INTO `casbin_rule` VALUES (1, '2024-11-09 18:27:37.900', NULL, NULL, 'g', '1', '1', '1', '', '', '');
INSERT INTO `casbin_rule` VALUES (2, '2024-11-09 18:27:37.912', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (3, '2024-11-09 18:27:37.916', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (4, '2024-11-09 18:27:37.923', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (5, '2024-11-09 18:27:37.928', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (6, '2024-11-09 18:27:37.931', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/page', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (7, '2024-11-09 18:27:37.935', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (8, '2024-11-09 18:27:37.938', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (9, '2024-11-09 18:27:37.941', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (10, '2024-11-09 18:27:37.944', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (11, '2024-11-09 18:27:37.948', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (12, '2024-11-09 18:27:37.952', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (13, '2024-11-09 18:27:37.957', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (14, '2024-11-09 18:27:37.961', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (15, '2024-11-09 18:27:37.965', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (16, '2024-11-09 18:27:37.968', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (17, '2024-11-09 18:27:37.971', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (18, '2024-11-09 18:27:37.974', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/createParent', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (19, '2024-11-09 18:27:37.978', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/listParent', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (20, '2024-11-09 18:27:37.981', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (21, '2024-11-09 18:27:37.984', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (22, '2024-11-09 18:27:37.988', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (23, '2024-11-09 18:27:37.992', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (24, '2024-11-09 18:27:37.996', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (25, '2024-11-09 18:27:37.999', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/tenantList', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (26, '2024-11-09 18:27:38.003', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/tenantList', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (27, '2024-11-09 18:27:38.006', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getMenu', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (28, '2024-11-09 18:27:38.010', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getMenuBtn', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (29, '2024-11-09 18:27:38.013', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getApi', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (30, '2024-11-09 18:27:38.017', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleMenu/setRoleMenu', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (31, '2024-11-09 18:27:38.020', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleBtn/setRoleBtn', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (32, '2024-11-09 18:27:38.024', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleApi/setRoleApi', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (33, '2024-11-09 18:27:38.029', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (34, '2024-11-09 18:27:38.035', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (35, '2024-11-09 18:27:38.039', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (36, '2024-11-09 18:27:38.043', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (37, '2024-11-09 18:27:38.046', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (38, '2024-11-09 18:27:38.049', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/resetPassword', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (39, '2024-11-10 21:48:24.965', NULL, NULL, 'g', '', '2', '2', '', '', '');
INSERT INTO `casbin_rule` VALUES (40, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/user/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (41, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/user/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (42, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/user/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (43, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/user/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (44, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/user/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (45, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/user/resetPassword', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (46, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (47, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (48, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (49, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (50, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (51, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/superAdmin/menu/tenantList', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (52, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/superAdmin/api/tenantList', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (53, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/getMenu', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (54, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/getMenuBtn', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (55, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/role/getApi', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (56, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/roleMenu/setRoleMenu', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (57, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/roleBtn/setRoleBtn', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (58, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '2', '2', '/admin-api/sys/roleApi/setRoleApi', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (59, '2024-11-10 21:48:24.967', NULL, NULL, 'p', '1', '1', '/admin-api/k8sApi/ns/GetPodsByNs', 'GET', '', '');

-- ----------------------------
-- Table structure for sys_api
-- ----------------------------
DROP TABLE IF EXISTS `sys_api`;
CREATE TABLE `sys_api`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `parent_id` bigint NULL DEFAULT 0 COMMENT '父ID',
  `name` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'api父级名称',
  `path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'api路径',
  `desc` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'api描述',
  `method` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '方法',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_api_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 43 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'api接口表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of sys_api
-- ----------------------------
INSERT INTO `sys_api` VALUES (1, '2024-11-07 10:55:55.993', '2024-11-07 10:55:55.993', NULL, 0, '租户', '', 'superAdmin', '');
INSERT INTO `sys_api` VALUES (2, '2024-11-07 10:55:47.456', '2024-11-07 10:55:47.456', NULL, 0, '菜单', '', 'superAdmin', '');
INSERT INTO `sys_api` VALUES (3, '2024-11-07 10:56:00.014', '2024-11-07 10:56:00.014', NULL, 0, 'api', '', 'superAdmin', '');
INSERT INTO `sys_api` VALUES (4, '2024-11-07 10:58:02.585', '2024-11-07 10:58:02.585', NULL, 1, '租户-create', '/admin-api/superAdmin/tenant/create', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (5, '2024-11-07 10:59:54.057', '2024-11-07 10:59:54.057', NULL, 1, '租户-delete', '/admin-api/superAdmin/tenant/delete', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (6, '2024-11-07 11:00:25.831', '2024-11-07 11:00:25.831', NULL, 1, '租户-update', '/admin-api/superAdmin/tenant/update', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (7, '2024-11-07 11:00:39.817', '2024-11-07 11:00:39.817', NULL, 1, '租户-get', '/admin-api/superAdmin/tenant/get', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (8, '2024-11-07 11:00:50.236', '2024-11-07 11:00:50.236', NULL, 1, '租户-page', '/admin-api/superAdmin/tenant/page', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (9, '2024-11-07 11:00:58.012', '2024-11-07 11:00:58.012', NULL, 1, '租户-list', '/admin-api/superAdmin/tenant/list', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (10, '2024-11-07 11:21:09.327', '2024-11-07 11:21:09.327', NULL, 2, '菜单-create', '/admin-api/superAdmin/menu/create', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (11, '2024-11-07 11:33:40.522', '2024-11-07 11:33:40.522', NULL, 2, '菜单-delete', '/admin-api/superAdmin/menu/delete', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (12, '2024-11-07 11:33:51.738', '2024-11-07 11:33:51.738', NULL, 2, '菜单-update', '/admin-api/superAdmin/menu/update', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (13, '2024-11-07 11:34:03.083', '2024-11-07 11:34:03.083', NULL, 2, '菜单-get', '/admin-api/superAdmin/menu/get', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (14, '2024-11-07 11:34:10.883', '2024-11-07 11:34:10.883', NULL, 2, '菜单-list', '/admin-api/superAdmin/menu/list', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (15, '2024-11-07 11:40:37.104', '2024-11-07 11:40:37.104', NULL, 3, 'api-create', '/admin-api/superAdmin/api/create', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (16, '2024-11-07 11:40:46.630', '2024-11-07 11:40:46.630', NULL, 3, 'api-delete', '/admin-api/superAdmin/api/delete', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (17, '2024-11-07 11:40:52.167', '2024-11-07 11:40:52.167', NULL, 3, 'api-update', '/admin-api/superAdmin/api/update', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (18, '2024-11-07 11:41:32.662', '2024-11-07 11:41:32.662', NULL, 3, 'api-get', '/admin-api/superAdmin/api/get', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (19, '2024-11-07 11:41:55.519', '2024-11-07 11:41:55.519', NULL, 3, 'api-list', '/admin-api/superAdmin/api/list', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (20, '2024-11-07 11:35:49.614', '2024-11-07 11:35:49.614', NULL, 3, 'api-父级-create', '/admin-api/superAdmin/api/createParent', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (21, '2024-11-07 11:40:08.425', '2024-11-07 11:40:08.425', NULL, 3, 'api-父级-list', '/admin-api/superAdmin/api/listParent', 'superAdmin', 'POST');
INSERT INTO `sys_api` VALUES (22, '2024-11-07 11:44:38.110', '2024-11-07 11:44:38.110', NULL, 0, '角色管理', '', '', '');
INSERT INTO `sys_api` VALUES (23, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-create', '/admin-api/sys/role/create', '角色-create', 'POST');
INSERT INTO `sys_api` VALUES (24, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-update', '/admin-api/sys/role/delete', '角色-update', 'POST');
INSERT INTO `sys_api` VALUES (25, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-delete', '/admin-api/sys/role/update', '角色-delete', 'POST');
INSERT INTO `sys_api` VALUES (26, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-get', '/admin-api/sys/role/get', '角色-get', 'POST');
INSERT INTO `sys_api` VALUES (27, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-list', '/admin-api/sys/role/list', '角色-list', 'POST');
INSERT INTO `sys_api` VALUES (28, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取菜单列表', '/admin-api/superAdmin/menu/tenantList', '获取菜单列表', 'POST');
INSERT INTO `sys_api` VALUES (29, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取api列表', '/admin-api/superAdmin/api/tenantList', '获取api列表', 'POST');
INSERT INTO `sys_api` VALUES (30, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取-角色-菜单-权限列表', '/admin-api/sys/role/getMenu', '获取-角色-菜单-权限列表', 'POST');
INSERT INTO `sys_api` VALUES (31, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取-角色-菜单下的按钮权限', '/admin-api/sys/role/getMenuBtn', '获获取-角色-菜单下的按钮权限', 'POST');
INSERT INTO `sys_api` VALUES (32, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取-角色-api-权限列表', '/admin-api/sys/role/getApi', '获取-角色-api-权限列表', 'POST');
INSERT INTO `sys_api` VALUES (33, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '设置-角色-菜单权限', '/admin-api/sys/roleMenu/setRoleMenu', '设置-角色-菜单权限', 'POST');
INSERT INTO `sys_api` VALUES (34, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '设置-角色-菜单下的按钮权限', '/admin-api/sys/roleBtn/setRoleBtn', '设置-角色-菜单下的按钮权限', 'POST');
INSERT INTO `sys_api` VALUES (35, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '设置-角色-api权限', '/admin-api/sys/roleApi/setRoleApi', '设置-角色-api权限', 'POST');
INSERT INTO `sys_api` VALUES (36, '2024-11-07 11:44:34.304', '2024-11-07 11:44:34.304', NULL, 0, '用户管理', '', '', '');
INSERT INTO `sys_api` VALUES (37, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 36, 'user-create', '/admin-api/sys/user/create', 'user-create', 'POST');
INSERT INTO `sys_api` VALUES (38, '2024-11-07 11:46:49.275', '2024-11-07 11:46:49.275', NULL, 36, 'user-delete', '/admin-api/sys/user/delete', 'user-delete', 'POST');
INSERT INTO `sys_api` VALUES (39, '2024-11-07 11:47:01.100', '2024-11-07 11:47:01.100', NULL, 36, 'user-update', '/admin-api/sys/user/update', 'user-update', 'POST');
INSERT INTO `sys_api` VALUES (40, '2024-11-07 11:47:06.638', '2024-11-07 11:47:06.638', NULL, 36, 'user-get', '/admin-api/sys/user/get', 'user-get', 'POST');
INSERT INTO `sys_api` VALUES (41, '2024-11-07 11:47:15.046', '2024-11-07 11:47:15.046', NULL, 36, 'user-list', '/admin-api/sys/user/list', 'user-list', 'POST');
INSERT INTO `sys_api` VALUES (42, '2024-11-07 11:47:41.585', '2024-11-07 11:47:41.585', NULL, 36, 'user-resetPassword', '/admin-api/sys/user/resetPassword', 'user-resetPassword', 'POST');

-- ----------------------------
-- Table structure for sys_area
-- ----------------------------
DROP TABLE IF EXISTS `sys_area`;
CREATE TABLE `sys_area`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `create_time` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` datetime NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `area_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '地区名称',
  `parent_id` bigint NULL DEFAULT NULL COMMENT '上级ID',
  `level` bigint NULL DEFAULT NULL COMMENT '等级（从0开始）',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '地区名称',
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `parent_id`(`parent_id` ASC) USING BTREE COMMENT '上级id',
  INDEX `idx_zsb_area_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_sys_area_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 682009 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '行政区域表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_area
-- ----------------------------
INSERT INTO `sys_area` VALUES (410102, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '中原区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410103, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '二七区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410104, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '管城回族区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410105, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '金水区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410106, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '上街区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410108, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '惠济区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410122, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '中牟县', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410171, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '郑州经济技术开发区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410172, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '郑州高新技术产业开发区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410173, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '郑州航空港经济综合实验区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410174, '2024-10-12 14:18:30', '2024-10-17 11:15:11', '郑东新区', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410181, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '巩义市', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410182, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '荥阳市', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410183, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '新密市', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410184, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '新郑市', 4101, 3, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `sys_area` VALUES (410185, '2022-05-12 14:10:50', '2022-05-12 14:10:50', '登封市', 4101, 3, NULL, NULL, NULL, NULL, NULL);

-- ----------------------------
-- Table structure for sys_menu
-- ----------------------------
DROP TABLE IF EXISTS `sys_menu`;
CREATE TABLE `sys_menu`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `menu_level` bigint NULL DEFAULT NULL COMMENT '菜单层级',
  `parent_id` bigint NULL DEFAULT NULL COMMENT '父菜单ID',
  `path` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '路由path',
  `name` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '路由name',
  `hidden` tinyint NULL DEFAULT NULL COMMENT '是否在列表隐藏 1是 2否',
  `component` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '对应前端文件路径',
  `sort` bigint NULL DEFAULT NULL COMMENT '排序标记',
  `active_name` text CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL COMMENT '附加属性',
  `keep_alive` bigint NULL DEFAULT NULL COMMENT '附加属性，1是 2否',
  `default_menu` bigint NULL DEFAULT NULL COMMENT '附加属性，1是 2否 4 superAdmin',
  `title` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '菜单名',
  `icon` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '菜单图标',
  `close_tab` tinyint NULL DEFAULT NULL COMMENT '附加属性，1是 2否',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_menu_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `fk_sys_menu_children`(`parent_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 15 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '菜单管理' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of sys_menu
-- ----------------------------
INSERT INTO `sys_menu` VALUES (1, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'superAdmin', 'superAdmin', 0, 'view/superAdmin/index.vue', 2, '', 0, 4, '超级管理员', 'user', 0);
INSERT INTO `sys_menu` VALUES (2, '2024-11-08 11:22:31.994', '2024-11-08 11:22:31.994', NULL, 0, 1, 'tenant', '租户管理', 2, 'view/superAdmin/tenant/tenant.vue', 1, '', 2, 4, '租户管理', 'baseball', 2);
INSERT INTO `sys_menu` VALUES (3, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 1, 'menu', 'menu', 0, 'view/superAdmin/menu/menu.vue', 2, '', 1, 4, '菜单管理', 'tickets', 0);
INSERT INTO `sys_menu` VALUES (4, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 1, 'api', 'api', 0, 'view/superAdmin/api/api.vue', 3, '', 1, 4, 'api管理', 'platform', 0);
INSERT INTO `sys_menu` VALUES (5, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'dashboard', 'dashboard', 0, 'view/dashboard/index.vue', 1, '', 0, 0, '仪表盘', 'odometer', 0);
INSERT INTO `sys_menu` VALUES (6, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'admin', 'admin', 0, 'view/admin/index.vue', 3, '', 0, 0, '管理员', 'user', 0);
INSERT INTO `sys_menu` VALUES (7, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'role', 'role', 0, 'view/admin/role/role.vue', 1, '', 0, 0, '角色管理', 'role', 0);
INSERT INTO `sys_menu` VALUES (8, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'user', 'user', 0, 'view/admin/user/user.vue', 2, '', 0, 0, '用户管理', 'coordinate', 0);
INSERT INTO `sys_menu` VALUES (9, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'operation', 'operation', 0, 'view/admin/operation/operationLog.vue', 3, '', 0, 0, '操作历史', 'pie-chart', 0);
INSERT INTO `sys_menu` VALUES (10, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'self', 'self', 1, 'view/self/self.vue', 4, '', 0, 0, '个人信息', 'message', 0);

-- ----------------------------
-- Table structure for sys_menu_btn
-- ----------------------------
DROP TABLE IF EXISTS `sys_menu_btn`;
CREATE TABLE `sys_menu_btn`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '按钮名称',
  `desc` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '按钮描述',
  `type` tinyint NULL DEFAULT 1 COMMENT '按钮类型 1 按钮',
  `menu_id` bigint NULL DEFAULT NULL COMMENT '菜单ID',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_menu_btn_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 93 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '菜单-按钮' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_menu_btn
-- ----------------------------
INSERT INTO `sys_menu_btn` VALUES (84, '2024-11-07 22:45:47.727', '2024-11-07 22:45:47.727', NULL, '增212', 'create212', 1, 12);
INSERT INTO `sys_menu_btn` VALUES (85, '2024-11-07 22:45:47.727', '2024-11-07 22:45:47.727', NULL, '增212', 'create12', 1, 12);
INSERT INTO `sys_menu_btn` VALUES (86, '2024-11-07 22:45:47.727', '2024-11-07 22:45:47.727', NULL, '删除112', 'delete112', 1, 12);
INSERT INTO `sys_menu_btn` VALUES (87, '2024-11-07 22:45:47.727', '2024-11-07 22:45:47.727', NULL, '修改112', 'update112', 1, 12);
INSERT INTO `sys_menu_btn` VALUES (88, '2024-11-07 22:45:47.727', '2024-11-07 22:45:47.727', NULL, '查询112', 'read112', 1, 12);
INSERT INTO `sys_menu_btn` VALUES (89, '2024-11-08 11:22:31.996', '2024-11-08 11:22:31.996', NULL, '增', 'create', 1, 13);
INSERT INTO `sys_menu_btn` VALUES (90, '2024-11-08 11:22:31.996', '2024-11-08 11:22:31.996', NULL, '删除', 'delete', 1, 13);
INSERT INTO `sys_menu_btn` VALUES (91, '2024-11-08 11:22:31.996', '2024-11-08 11:22:31.996', NULL, '修改', 'update', 1, 13);
INSERT INTO `sys_menu_btn` VALUES (92, '2024-11-08 11:22:31.996', '2024-11-08 11:22:31.996', NULL, '查询', 'read', 1, 13);

-- ----------------------------
-- Table structure for sys_operate_log
-- ----------------------------
DROP TABLE IF EXISTS `sys_operate_log`;
CREATE TABLE `sys_operate_log`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `title` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '系统模块',
  `type` bigint NULL DEFAULT NULL COMMENT '操作类型',
  `nickname` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '操作人员',
  `method` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '请求方式',
  `url` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '操作方法',
  `req` varchar(4000) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '请求参数',
  `resp` varchar(4000) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '返回参数',
  `status` bigint NULL DEFAULT NULL COMMENT '操作状态',
  `use_time` bigint NULL DEFAULT NULL COMMENT '执行时长(毫秒)',
  `browser` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '浏览器',
  `os` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '操作系统',
  `ip` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '操作IP',
  `opr_time` datetime(3) NULL DEFAULT NULL COMMENT '操作时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_operate_log_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 5 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '系统操作日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_operate_log
-- ----------------------------
INSERT INTO `sys_operate_log` VALUES (1, '2024-12-15 01:05:39.397', '2024-12-15 01:05:39.397', NULL, 1, 1, 'user', 0, '超管昵称', 'POST', '/admin-api/sys/user/list', '{\"email\":\"\",\"mobile\":\"\",\"nickname\":\"\",\"pageNum\":1,\"pageSize\":10,\"status\":1,\"tenantId\":2}', '{\"code\":200,\"msg\":\"ok\",\"data\":{\"list\":[{\"id\":2,\"mobile\":\"admin2\",\"sysType\":1,\"openID\":\"\",\"unionID\":\"\",\"isFirstLogin\":1,\"status\":1,\"deptID\":0,\"remark\":\"\",\"loginTime\":\"\",\"loginIp\":\"\",\"loginOs\":\"\",\"loginBrowser\":\"\",\"createdBy\":\"\",\"updatedBy\":\"\",\"tenantId\":0,\"roleID\":0,\"sysUserInfo\":{\"userId\":0,\"nickname\":\"\",\"mobileCountryCode\":\"\",\"email\":\"\",\"age\":0,\"sex\":0,\"avatar\":\"\"},\"sysTenant\":{\"id\":0,\"name\":\"\",\"sysRoles\":null},\"sysRole\":{\"id\":0,\"createdAt\":\"\",\"updatedAt\":\"\",\"deletedAt\":\"\",\"name\":\"\",\"parentId\":0,\"defaultRouter\":\"\",\"children\":null,\"sysMenus\":null,\"sysUsers\":null},\"sysRoles\":[]}],\"total\":1}}', 0, 54, 'Other ', 'Other ', '192.168.8.1', '2024-12-15 01:05:39.397');
INSERT INTO `sys_operate_log` VALUES (2, '2024-12-15 01:05:40.556', '2024-12-15 01:05:40.556', NULL, 1, 1, 'user', 0, '超管昵称', 'POST', '/admin-api/sys/user/list', '{\"email\":\"\",\"mobile\":\"\",\"nickname\":\"\",\"pageNum\":1,\"pageSize\":10,\"status\":1,\"tenantId\":2}', '{\"code\":200,\"msg\":\"ok\",\"data\":{\"list\":[{\"id\":2,\"mobile\":\"admin2\",\"sysType\":1,\"openID\":\"\",\"unionID\":\"\",\"isFirstLogin\":1,\"status\":1,\"deptID\":0,\"remark\":\"\",\"loginTime\":\"\",\"loginIp\":\"\",\"loginOs\":\"\",\"loginBrowser\":\"\",\"createdBy\":\"\",\"updatedBy\":\"\",\"tenantId\":0,\"roleID\":0,\"sysUserInfo\":{\"userId\":0,\"nickname\":\"\",\"mobileCountryCode\":\"\",\"email\":\"\",\"age\":0,\"sex\":0,\"avatar\":\"\"},\"sysTenant\":{\"id\":0,\"name\":\"\",\"sysRoles\":null},\"sysRole\":{\"id\":0,\"createdAt\":\"\",\"updatedAt\":\"\",\"deletedAt\":\"\",\"name\":\"\",\"parentId\":0,\"defaultRouter\":\"\",\"children\":null,\"sysMenus\":null,\"sysUsers\":null},\"sysRoles\":[]}],\"total\":1}}', 0, 66, 'Other ', 'Other ', '192.168.8.1', '2024-12-15 01:05:40.556');
INSERT INTO `sys_operate_log` VALUES (3, '2024-12-15 01:05:50.136', '2024-12-15 01:05:50.136', NULL, 1, 1, 'user', 0, '超管昵称', 'POST', '/admin-api/sys/user/list', '{\"email\":\"\",\"mobile\":\"\",\"nickname\":\"\",\"pageNum\":1,\"pageSize\":10,\"status\":1,\"tenantId\":2}', '{\"code\":200,\"msg\":\"ok\",\"data\":{\"list\":[{\"id\":2,\"mobile\":\"admin2\",\"sysType\":1,\"openID\":\"\",\"unionID\":\"\",\"isFirstLogin\":1,\"status\":1,\"deptID\":0,\"remark\":\"\",\"loginTime\":\"\",\"loginIp\":\"\",\"loginOs\":\"\",\"loginBrowser\":\"\",\"createdBy\":\"\",\"updatedBy\":\"\",\"tenantId\":0,\"roleID\":0,\"sysUserInfo\":{\"userId\":0,\"nickname\":\"\",\"mobileCountryCode\":\"\",\"email\":\"\",\"age\":0,\"sex\":0,\"avatar\":\"\"},\"sysTenant\":{\"id\":0,\"name\":\"\",\"sysRoles\":null},\"sysRole\":{\"id\":0,\"createdAt\":\"\",\"updatedAt\":\"\",\"deletedAt\":\"\",\"name\":\"\",\"parentId\":0,\"defaultRouter\":\"\",\"children\":null,\"sysMenus\":null,\"sysUsers\":null},\"sysRoles\":[]}],\"total\":1}}', 0, 44, 'Other ', 'Other ', '192.168.8.1', '2024-12-15 01:05:50.136');
INSERT INTO `sys_operate_log` VALUES (4, '2024-12-15 01:05:50.993', '2024-12-15 01:05:50.993', NULL, 1, 1, 'user', 0, '超管昵称', 'POST', '/admin-api/sys/user/list', '{\"email\":\"\",\"mobile\":\"\",\"nickname\":\"\",\"pageNum\":1,\"pageSize\":10,\"status\":1,\"tenantId\":2}', '{\"code\":200,\"msg\":\"ok\",\"data\":{\"list\":[{\"id\":2,\"mobile\":\"admin2\",\"sysType\":1,\"openID\":\"\",\"unionID\":\"\",\"isFirstLogin\":1,\"status\":1,\"deptID\":0,\"remark\":\"\",\"loginTime\":\"\",\"loginIp\":\"\",\"loginOs\":\"\",\"loginBrowser\":\"\",\"createdBy\":\"\",\"updatedBy\":\"\",\"tenantId\":0,\"roleID\":0,\"sysUserInfo\":{\"userId\":0,\"nickname\":\"\",\"mobileCountryCode\":\"\",\"email\":\"\",\"age\":0,\"sex\":0,\"avatar\":\"\"},\"sysTenant\":{\"id\":0,\"name\":\"\",\"sysRoles\":null},\"sysRole\":{\"id\":0,\"createdAt\":\"\",\"updatedAt\":\"\",\"deletedAt\":\"\",\"name\":\"\",\"parentId\":0,\"defaultRouter\":\"\",\"children\":null,\"sysMenus\":null,\"sysUsers\":null},\"sysRoles\":[]}],\"total\":1}}', 0, 49, 'Other ', 'Other ', '192.168.8.1', '2024-12-15 01:05:50.993');

-- ----------------------------
-- Table structure for sys_role
-- ----------------------------
DROP TABLE IF EXISTS `sys_role`;
CREATE TABLE `sys_role`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `name` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL COMMENT '角色名称',
  `parent_id` bigint NULL DEFAULT NULL COMMENT '父角色ID',
  `default_router` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT 'dashboard' COMMENT '默认路由',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_role_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 6 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role
-- ----------------------------
INSERT INTO `sys_role` VALUES (1, '2024-11-07 15:49:59.000', '2024-11-07 15:50:03.000', NULL, 1, 'superadmin', 0, 'dashboard');
INSERT INTO `sys_role` VALUES (2, '2024-11-07 21:34:44.655', '2024-11-07 22:28:07.832', NULL, 2, 'ydb-admin', 0, 'dashboard');
INSERT INTO `sys_role` VALUES (3, '2024-11-08 09:35:39.468', '2024-11-08 09:35:39.468', NULL, 2, 'ydb-admin1', 1, 'dashboard');
INSERT INTO `sys_role` VALUES (4, '2024-11-08 09:40:53.652', '2024-11-08 09:40:53.652', NULL, 3, '3db-admin', 0, 'dashboard');
INSERT INTO `sys_role` VALUES (5, '2024-11-08 10:01:31.751', '2024-11-08 10:01:31.751', NULL, 3, '3db-admin2', 0, 'dashboard');

-- ----------------------------
-- Table structure for sys_role_btn
-- ----------------------------
DROP TABLE IF EXISTS `sys_role_btn`;
CREATE TABLE `sys_role_btn`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `role_id` bigint NULL DEFAULT NULL COMMENT '角色ID',
  `menu_id` bigint NULL DEFAULT NULL COMMENT '菜单ID',
  `btn_id` bigint NULL DEFAULT NULL COMMENT '按钮ID',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `un_roleid_btnid`(`role_id` ASC, `btn_id` ASC) USING BTREE,
  INDEX `idx_sys_role_btn_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 9 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色-按钮表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role_btn
-- ----------------------------
INSERT INTO `sys_role_btn` VALUES (1, '2024-11-07 23:42:55.548', '2024-11-07 23:42:55.548', NULL, 2, 2, 12, 84);
INSERT INTO `sys_role_btn` VALUES (2, '2024-11-07 23:42:55.549', '2024-11-07 23:42:55.549', NULL, 2, 2, 12, 85);
INSERT INTO `sys_role_btn` VALUES (5, '2024-11-08 09:59:32.644', '2024-11-08 09:59:32.644', NULL, 3, 4, 12, 84);
INSERT INTO `sys_role_btn` VALUES (6, '2024-11-08 09:59:32.646', '2024-11-08 09:59:32.646', NULL, 3, 4, 12, 85);
INSERT INTO `sys_role_btn` VALUES (7, '2024-11-08 10:04:01.508', '2024-11-08 10:04:01.508', NULL, 3, 5, 12, 84);
INSERT INTO `sys_role_btn` VALUES (8, '2024-11-08 10:04:01.509', '2024-11-08 10:04:01.509', NULL, 3, 5, 12, 85);

-- ----------------------------
-- Table structure for sys_role_menu
-- ----------------------------
DROP TABLE IF EXISTS `sys_role_menu`;
CREATE TABLE `sys_role_menu`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `role_id` bigint NULL DEFAULT NULL COMMENT '角色ID',
  `menu_id` bigint NULL DEFAULT NULL COMMENT '菜单ID',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `un_roleid_menuid`(`role_id` ASC, `menu_id` ASC) USING BTREE,
  INDEX `idx_sys_role_menu_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 35 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色-按钮表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role_menu
-- ----------------------------
INSERT INTO `sys_role_menu` VALUES (5, '2024-11-08 09:44:27.019', '2024-11-08 09:44:27.019', NULL, 3, 4, 1);
INSERT INTO `sys_role_menu` VALUES (6, '2024-11-08 09:44:27.023', '2024-11-08 09:44:27.023', NULL, 3, 4, 2);
INSERT INTO `sys_role_menu` VALUES (7, '2024-11-08 09:44:27.024', '2024-11-08 09:44:27.024', NULL, 3, 4, 3);
INSERT INTO `sys_role_menu` VALUES (8, '2024-11-08 09:44:27.025', '2024-11-08 09:44:27.025', NULL, 3, 4, 12);
INSERT INTO `sys_role_menu` VALUES (9, '2024-11-08 10:03:58.223', '2024-11-08 10:03:58.223', NULL, 3, 5, 1);
INSERT INTO `sys_role_menu` VALUES (10, '2024-11-08 10:03:58.228', '2024-11-08 10:03:58.228', NULL, 3, 5, 2);
INSERT INTO `sys_role_menu` VALUES (11, '2024-11-08 10:03:58.230', '2024-11-08 10:03:58.230', NULL, 3, 5, 3);
INSERT INTO `sys_role_menu` VALUES (12, '2024-11-08 10:03:58.231', '2024-11-08 10:03:58.231', NULL, 3, 5, 12);
INSERT INTO `sys_role_menu` VALUES (13, '2024-11-08 10:44:33.349', '2024-11-08 10:44:33.349', NULL, 2, 2, 1);
INSERT INTO `sys_role_menu` VALUES (14, '2024-11-08 10:44:33.350', '2024-11-08 10:44:33.350', NULL, 2, 2, 2);
INSERT INTO `sys_role_menu` VALUES (29, '2024-11-08 11:39:00.725', '2024-11-08 11:39:00.725', NULL, 1, 1, 3);
INSERT INTO `sys_role_menu` VALUES (30, '2024-11-08 11:39:00.726', '2024-11-08 11:39:00.726', NULL, 1, 1, 5);
INSERT INTO `sys_role_menu` VALUES (31, '2024-11-08 11:39:00.727', '2024-11-08 11:39:00.727', NULL, 1, 1, 6);
INSERT INTO `sys_role_menu` VALUES (32, '2024-11-08 11:39:00.729', '2024-11-08 11:39:00.729', NULL, 1, 1, 8);
INSERT INTO `sys_role_menu` VALUES (33, '2024-11-08 11:39:00.730', '2024-11-08 11:39:00.730', NULL, 1, 1, 9);
INSERT INTO `sys_role_menu` VALUES (34, '2024-11-08 11:39:00.731', '2024-11-08 11:39:00.731', NULL, 1, 1, 13);

-- ----------------------------
-- Table structure for sys_tenant
-- ----------------------------
DROP TABLE IF EXISTS `sys_tenant`;
CREATE TABLE `sys_tenant`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '租户名称',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_tenant_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '租户表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_tenant
-- ----------------------------
INSERT INTO `sys_tenant` VALUES (1, '2024-11-06 19:14:30.687', '2024-11-06 19:14:30.687', NULL, 'superAdmin');
INSERT INTO `sys_tenant` VALUES (2, '2024-11-07 15:52:15.778', '2024-11-07 15:52:15.778', NULL, '一点半');
INSERT INTO `sys_tenant` VALUES (3, '2024-11-08 09:39:11.213', '2024-11-08 09:39:11.213', NULL, '3点半公司');

-- ----------------------------
-- Table structure for sys_user
-- ----------------------------
DROP TABLE IF EXISTS `sys_user`;
CREATE TABLE `sys_user`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `role_id` bigint NULL DEFAULT NULL COMMENT '当前角色ID',
  `mobile` varchar(11) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '用户手机号/账号',
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '用户登录密码',
  `sys_type` int NULL DEFAULT NULL COMMENT '系统类型 1平台管理 2商家 3用户',
  `open_id` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '用户唯一标识 OpenID',
  `session_key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '会话密钥',
  `union_id` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '用户在微信开放平台账号下的唯一标识UnionID（若当前小程序已绑定到微信开放平台账号',
  `is_first_login` int NULL DEFAULT 1 COMMENT '是否首次登录 1是 2否',
  `status` int NULL DEFAULT 1 COMMENT '用户是否被冻结 1正常 2冻结',
  `remark` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '备注信息',
  `login_time` datetime(3) NULL DEFAULT NULL COMMENT '登录时间',
  `login_ip` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '登录ip',
  `login_os` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '登录os',
  `login_browser` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '登录浏览器',
  `created_by` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '创建者',
  `updated_by` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '更新者',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_user_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 23 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_user
-- ----------------------------
INSERT INTO `sys_user` VALUES (1, '2024-11-06 19:02:25.674', '2024-11-09 18:55:13.401', NULL, 1, 1, 'superadmin', '$2a$10$Wwg/NBOOmV2BvGtG4Y3K..k99XlA8NySi3N5acltkstg2Po3K9Aue', 1, '', '', '', 1, 1, '', NULL, '', '', '', '', '');
INSERT INTO `sys_user` VALUES (2, '2024-11-08 10:47:10.689', '2024-11-08 10:47:10.689', NULL, 2, 2, 'admin2', '$2a$10$NarvVRdmrwPgsBeCumT.ku3.iis0rsrjSs5RX3MQ4j6hQc1DlSKWC', 1, '', '', '', 1, 1, '', NULL, '', '', '', '', '');
INSERT INTO `sys_user` VALUES (3, '2024-11-08 09:52:25.738', '2024-11-08 09:52:25.738', NULL, 3, 4, 'admin3', '$2a$10$bs.MNNut0URbYK5M7ouI4OGlqVo.zQmuyIAniD8maVUuXsvvfkM3y', 1, '', '', '', 1, 1, '', NULL, '', '', '', '', '');
INSERT INTO `sys_user` VALUES (22, '2024-11-08 10:57:33.162', '2024-11-10 21:26:20.779', '2024-11-10 21:38:12.276', 2, 2, 'admin21', '$2a$10$QjY9xmw59GOfc0DB6AyWOO49SsI.W/uXNj2G4FRr/ANruKGmM8GHi', 1, '', '', '', 1, 1, '', NULL, '', '', '', '', '');

-- ----------------------------
-- Table structure for sys_user_info
-- ----------------------------
DROP TABLE IF EXISTS `sys_user_info`;
CREATE TABLE `sys_user_info`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `user_id` bigint NULL DEFAULT NULL COMMENT 'userID',
  `nickname` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL COMMENT '用户昵称',
  `mobile_country_code` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '86' COMMENT '手机号国家代码',
  `email` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '用户邮箱',
  `age` int NULL DEFAULT NULL COMMENT '年龄',
  `sex` int NULL DEFAULT NULL COMMENT '性别 1女 2男',
  `avatar` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT 'https://dummyimage.com/200x200/1f75ab/ffffff.png' COMMENT '用户头像',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_user_info_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 12 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户信息表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_user_info
-- ----------------------------
INSERT INTO `sys_user_info` VALUES (1, '2024-11-07 10:44:13.000', '2024-11-07 10:44:15.000', NULL, 0, 1, '超管昵称', '86', '1@1.com', 1, 1, 'https://dummyimage.com/200x200/1f75ab/ffffff.png');
INSERT INTO `sys_user_info` VALUES (2, '2024-11-07 18:20:39.505', '2024-11-07 18:20:39.505', NULL, 1, 2, '001', '86', 'f.mhmyir@1001.com', 0, 0, 'http://dummyimage.com/001');
INSERT INTO `sys_user_info` VALUES (3, '2024-11-07 18:22:13.162', '2024-11-07 18:22:13.162', NULL, 2, 3, '001', '86', 'f.mhmyir@1001.com', 0, 0, 'http://dummyimage.com/001');
INSERT INTO `sys_user_info` VALUES (4, '2024-11-07 19:03:10.347', '2024-11-07 19:03:10.347', NULL, 2, 15, '001', '86', 'f.mhmyir@1001.com', 0, 0, 'http://dummyimage.com/001');
INSERT INTO `sys_user_info` VALUES (5, '2024-11-07 21:35:27.124', '2024-11-07 21:35:27.124', NULL, 2, 16, '001', '86', 'f.mhmyir@1001.com', 0, 0, 'http://dummyimage.com/001');
INSERT INTO `sys_user_info` VALUES (6, '2024-11-07 21:37:41.846', '2024-11-07 21:37:41.846', NULL, 2, 17, '001', '86', 'f.mhmyir@1001.com', 0, 0, 'http://dummyimage.com/001');
INSERT INTO `sys_user_info` VALUES (7, '2024-11-07 21:40:01.743', '2024-11-07 21:40:01.743', NULL, 2, 18, '001', '86', 'f.mhmyir@1001.com', 0, 0, 'http://dummyimage.com/001');
INSERT INTO `sys_user_info` VALUES (8, '2024-11-07 21:42:52.807', '2024-11-07 21:42:52.807', NULL, 2, 19, '021', '86', '21@2.com', 0, 0, 'http://dummyimage.com/021');
INSERT INTO `sys_user_info` VALUES (9, '2024-11-08 09:52:25.749', '2024-11-08 09:52:25.749', NULL, 3, 20, 'admin3-nk', '86', 'f.mhmyir@3.com', 0, 0, 'http://dummyimage.com/3');
INSERT INTO `sys_user_info` VALUES (10, '2024-11-08 10:47:10.694', '2024-11-08 10:47:10.694', NULL, 2, 21, 'admin2-nk', '86', 'f.mhmyir@2.com', 0, 0, 'http://dummyimage.com/2');
INSERT INTO `sys_user_info` VALUES (11, '2024-11-08 10:57:33.170', '2024-11-10 21:26:20.784', '2024-11-10 21:38:12.277', 2, 22, '金水区22', '86', 'f.mhmyir@22', 0, 0, 'http://dummyimage.com/100x10022');

-- ----------------------------
-- Table structure for sys_user_role
-- ----------------------------
DROP TABLE IF EXISTS `sys_user_role`;
CREATE TABLE `sys_user_role`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `role_id` bigint NULL DEFAULT NULL COMMENT '角色ID',
  `user_id` bigint NULL DEFAULT NULL COMMENT '用户ID',
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_user_role_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 20 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_user_role
-- ----------------------------
INSERT INTO `sys_user_role` VALUES (15, '2024-11-07 21:40:01.742', '2024-11-07 21:40:01.742', NULL, 13, 18, 2);
INSERT INTO `sys_user_role` VALUES (16, '2024-11-07 21:42:52.805', '2024-11-07 21:42:52.805', NULL, 13, 19, 2);
INSERT INTO `sys_user_role` VALUES (17, '2024-11-08 09:52:25.746', '2024-11-08 09:52:25.746', NULL, 3, 20, 3);
INSERT INTO `sys_user_role` VALUES (18, '2024-11-08 10:47:10.692', '2024-11-08 10:47:10.692', NULL, 2, 21, 2);
INSERT INTO `sys_user_role` VALUES (19, '2024-11-08 10:57:33.168', '2024-11-08 10:57:33.168', '2024-11-10 21:35:29.308', 2, 22, 2);

-- ----------------------------
-- Table structure for sys_user_token
-- ----------------------------
DROP TABLE IF EXISTS `sys_user_token`;
CREATE TABLE `sys_user_token`  (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `user_id` bigint NULL DEFAULT NULL COMMENT '用户id',
  `token` varchar(4000) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'token',
  `token_type` bigint NULL DEFAULT 1 COMMENT 'token类型 1 jwt',
  `tenant_id` bigint NULL DEFAULT NULL COMMENT '用户所属租户id',
  `exp` bigint NULL DEFAULT NULL COMMENT '过期时间',
  `iat` bigint NULL DEFAULT NULL COMMENT '签发时间',
  `status` bigint NULL DEFAULT 1 COMMENT '状态 1 正常 2 冻结',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_sys_user_token_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户token表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_user_token
-- ----------------------------
INSERT INTO `sys_user_token` VALUES (1, '2024-12-14 00:37:15.757', '2024-12-14 00:37:15.760', NULL, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3MzQxOTQyMzUsImlhdCI6MTczNDEwNzgzNSwiaXNzIjoiZ2ctYWRtaW4iLCJ1c2VySnd0SW5mbyI6IntcInRva2VuSWRcIjoxLFwiaWRcIjoxLFwibW9iaWxlXCI6XCJcIixcIm5pY2tuYW1lXCI6XCLotoXnrqHmmLXnp7BcIixcImF2YXRhclwiOlwiaHR0cHM6Ly9kdW1teWltYWdlLmNvbS8yMDB4MjAwLzFmNzVhYi9mZmZmZmYucG5nXCIsXCJzdGF0dXNcIjoxLFwicm9sZUlkXCI6MSxcInN5c1R5cGVcIjoxLFwidGVuYW50SWRcIjoxLFwidGVuYW50TmFtZVwiOlwiXCJ9In0.GDQ5pF-8boqPbexX9AxxkHOqpPaEv4cFdx17BBN-Yiw', 1, 1, 1734194235, 0, 1);
INSERT INTO `sys_user_token` VALUES (2, '2024-12-15 00:58:18.628', '2024-12-15 00:58:18.633', NULL, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3MzQyODE4OTgsImlhdCI6MTczNDE5NTQ5OCwiaXNzIjoiZ2ctYWRtaW4iLCJ1c2VySnd0SW5mbyI6IntcInRva2VuSWRcIjoyLFwiaWRcIjoxLFwibW9iaWxlXCI6XCJcIixcIm5pY2tuYW1lXCI6XCLotoXnrqHmmLXnp7BcIixcImF2YXRhclwiOlwiaHR0cHM6Ly9kdW1teWltYWdlLmNvbS8yMDB4MjAwLzFmNzVhYi9mZmZmZmYucG5nXCIsXCJzdGF0dXNcIjoxLFwicm9sZUlkXCI6MSxcInN5c1R5cGVcIjoxLFwidGVuYW50SWRcIjoxLFwidGVuYW50TmFtZVwiOlwiXCJ9In0.tzAvGiUq4eWXtbQAHEsfGzZIyPjmlSbgAvZHqDjvbo4', 1, 1, 1734281898, 0, 1);

SET FOREIGN_KEY_CHECKS = 1;
