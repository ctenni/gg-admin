/*
 Navicat Premium Data Transfer

 Source Server         : 192.168.8.10
 Source Server Type    : MySQL
 Source Server Version : 80200
 Source Host           : 192.168.8.10:3306
 Source Schema         : gg_admin

 Target Server Type    : MySQL
 Target Server Version : 80200
 File Encoding         : 65001

 Date: 08/11/2024 23:45:26
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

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
  `default_menu` bigint NULL DEFAULT NULL COMMENT '附加属性，1是 2否',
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
INSERT INTO `sys_menu` VALUES (6, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'about', 'about', 0, 'view/about/index.vue', 100, '', 0, 0, '关于我们', 'info-filled', 0);
INSERT INTO `sys_menu` VALUES (7, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'admin', 'admin', 0, 'view/admin/index.vue', 3, '', 0, 0, '管理员', 'user', 0);
INSERT INTO `sys_menu` VALUES (8, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'role', 'role', 0, 'view/admin/role/role.vue', 1, '', 0, 0, '角色管理', 'role', 0);
INSERT INTO `sys_menu` VALUES (9, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'user', 'user', 0, 'view/admin/user/user.vue', 2, '', 0, 0, '用户管理', 'coordinate', 0);
INSERT INTO `sys_menu` VALUES (10, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'operation', 'operation', 0, 'view/admin/operation/operationLog.vue', 3, '', 0, 0, '操作历史', 'pie-chart', 0);
INSERT INTO `sys_menu` VALUES (11, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'self', 'self', 1, 'view/self/self.vue', 4, '', 0, 0, '个人信息', 'message', 0);
INSERT INTO `sys_menu` VALUES (12, '2024-11-07 22:36:03.606', '2024-11-07 22:45:47.736', NULL, 0, 0, 'routerHolder12', 'routerHolder12', 2, 'vie/rabcyiji/rabc12', 1, '', 2, 2, 'rabc12', 'baseball 12', 2);

SET FOREIGN_KEY_CHECKS = 1;
