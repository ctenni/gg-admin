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

 Date: 09/11/2024 18:29:11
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
  INDEX `idx_casbin_rule_deleted_at`(`deleted_at` ASC) USING BTREE,
  UNIQUE INDEX `idx_casbin_rule`(`ptype` ASC, `v0` ASC, `v1` ASC, `v2` ASC, `v3` ASC, `v4` ASC, `v5` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 100 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'casbin_rule 规则表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of casbin_rule
-- ----------------------------
-- 租户
INSERT INTO `casbin_rule` VALUES (1, '2024-11-09 18:27:37.900', NULL, NULL, 'g', '1', '1', '1', '', '', '');
INSERT INTO `casbin_rule` VALUES (2, '2024-11-09 18:27:37.912', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (3, '2024-11-09 18:27:37.916', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (4, '2024-11-09 18:27:37.923', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (5, '2024-11-09 18:27:37.928', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (6, '2024-11-09 18:27:37.931', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/page', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (7, '2024-11-09 18:27:37.935', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/list', 'POST', '', '');
-- 菜单
INSERT INTO `casbin_rule` VALUES (8, '2024-11-09 18:27:37.938', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (9, '2024-11-09 18:27:37.941', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (10, '2024-11-09 18:27:37.944', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (11, '2024-11-09 18:27:37.948', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (12, '2024-11-09 18:27:37.952', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/list', 'POST', '', '');
-- api
INSERT INTO `casbin_rule` VALUES (13, '2024-11-09 18:27:37.957', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (14, '2024-11-09 18:27:37.961', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (15, '2024-11-09 18:27:37.965', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (16, '2024-11-09 18:27:37.968', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (17, '2024-11-09 18:27:37.971', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (18, '2024-11-09 18:27:37.974', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/createParent', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (19, '2024-11-09 18:27:37.978', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/listParent', 'POST', '', '');
-- 角色
INSERT INTO `casbin_rule` VALUES (20, '2024-11-09 18:27:37.981', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (21, '2024-11-09 18:27:37.984', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (22, '2024-11-09 18:27:37.988', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (23, '2024-11-09 18:27:37.992', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (24, '2024-11-09 18:27:37.996', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/list', 'POST', '', '');
-- 角色设置权限相关
INSERT INTO `casbin_rule` VALUES (25, '2024-11-09 18:27:37.999', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/tenantList', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (26, '2024-11-09 18:27:38.003', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/tenantList', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (27, '2024-11-09 18:27:38.006', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getMenu', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (28, '2024-11-09 18:27:38.010', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getMenuBtn', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (29, '2024-11-09 18:27:38.013', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getApi', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (30, '2024-11-09 18:27:38.017', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleMenu/setRoleMenu', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (31, '2024-11-09 18:27:38.020', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleBtn/setRoleBtn', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (32, '2024-11-09 18:27:38.024', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleApi/setRoleApi', 'POST', '', '');
-- 用户
INSERT INTO `casbin_rule` VALUES (33, '2024-11-09 18:27:38.029', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/create', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (34, '2024-11-09 18:27:38.035', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (35, '2024-11-09 18:27:38.039', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/update', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (36, '2024-11-09 18:27:38.043', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/get', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (37, '2024-11-09 18:27:38.046', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/list', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (38, '2024-11-09 18:27:38.049', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/resetPassword', 'POST', '', '');

-- 操作日志
INSERT INTO `casbin_rule` VALUES (39, '2024-11-09 18:27:38.049', NULL, NULL, 'p', '1', '1', '/admin-api/sys/operateLog/delete', 'POST', '', '');
INSERT INTO `casbin_rule` VALUES (40, '2024-11-09 18:27:38.049', NULL, NULL, 'p', '1', '1', '/admin-api/sys/operateLog/page', 'POST', '', '');

SET FOREIGN_KEY_CHECKS = 1;
