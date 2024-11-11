/*
 Navicat Premium Data Transfer

 Source Server         : 0.10-dev-gg_admin
 Source Server Type    : MySQL
 Source Server Version : 80200
 Source Host           : 192.168.0.10:3306
 Source Schema         : gg_admin

 Target Server Type    : MySQL
 Target Server Version : 80200
 File Encoding         : 65001

 Date: 09/11/2024 18:46:12
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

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
) ENGINE = InnoDB AUTO_INCREMENT = 100 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'api接口表' ROW_FORMAT = DYNAMIC;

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

INSERT INTO `sys_api` VALUES (43, '2024-11-07 11:44:34.304', '2024-11-07 11:44:34.304', NULL, 0, '操作日志', '', '', '');
INSERT INTO `sys_api` VALUES (44, '2024-11-07 11:46:49.275', '2024-11-07 11:46:49.275', NULL, 43, 'operateLog-delete', '/admin-api/sys/operateLog/delete', 'operateLog-delete', 'POST');
INSERT INTO `sys_api` VALUES (45, '2024-11-07 11:47:15.046', '2024-11-07 11:47:15.046', NULL, 43, 'operateLog-list', '/admin-api/sys/operateLog/page', 'operateLog-page', 'POST');



SET FOREIGN_KEY_CHECKS = 1;
