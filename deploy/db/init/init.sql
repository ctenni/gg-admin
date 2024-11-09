-- ----------------------------
-- Records of sys_tenant
-- ----------------------------
INSERT INTO `gg_admin`. `gg_admin`.`sys_tenant` VALUES (1, '2024-11-06 19:14:30.687', '2024-11-06 19:14:30.687', NULL, 'superAdmin');
-- ----------------------------
-- Records of sys_role
-- ----------------------------
INSERT INTO `gg_admin`.`sys_role` VALUES (1, '2024-11-07 15:49:59.000', '2024-11-07 15:50:03.000', NULL, 1, 'superadmin', 0, 'dashboard');
-- ----------------------------
-- Records of sys_user
-- ----------------------------
INSERT INTO `gg_admin`.`sys_user` (`id`, `created_at`, `updated_at`, `deleted_at`, `tenant_id`, `role_id`, `mobile`, `password`, `sys_type`, `open_id`, `session_key`, `union_id`, `is_first_login`, `status`, `remark`, `login_time`, `login_ip`, `login_os`, `login_browser`, `created_by`, `updated_by`) VALUES (1, '2024-11-06 19:02:25.674', '2024-11-09 18:55:13.401', NULL, 1, 1, 'superadmin', '$2a$10$Wwg/NBOOmV2BvGtG4Y3K..k99XlA8NySi3N5acltkstg2Po3K9Aue', 1, '', '', '', 1, 1, '', NULL, '', '', '', '', '');

-- ----------------------------
-- Records of sys_menu
-- ----------------------------
INSERT INTO `gg_admin`. `sys_menu` VALUES (1, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'superAdmin', 'superAdmin', 0, 'view/superAdmin/index.vue', 2, '', 0, 4, '超级管理员', 'user', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (2, '2024-11-08 11:22:31.994', '2024-11-08 11:22:31.994', NULL, 0, 1, 'tenant', '租户管理', 2, 'view/superAdmin/tenant/tenant.vue', 1, '', 2, 4, '租户管理', 'baseball', 2);
INSERT INTO `gg_admin`. `sys_menu` VALUES (3, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 1, 'menu', 'menu', 0, 'view/superAdmin/menu/menu.vue', 2, '', 1, 4, '菜单管理', 'tickets', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (4, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 1, 'api', 'api', 0, 'view/superAdmin/api/api.vue', 3, '', 1, 4, 'api管理', 'platform', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (5, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'dashboard', 'dashboard', 0, 'view/dashboard/index.vue', 1, '', 0, 0, '仪表盘', 'odometer', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (6, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'admin', 'admin', 0, 'view/admin/index.vue', 3, '', 0, 0, '管理员', 'user', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (7, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'role', 'role', 0, 'view/admin/role/role.vue', 1, '', 0, 0, '角色管理', 'role', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (8, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'user', 'user', 0, 'view/admin/user/user.vue', 2, '', 0, 0, '用户管理', 'coordinate', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (9, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 7, 'operation', 'operation', 0, 'view/admin/operation/operationLog.vue', 3, '', 0, 0, '操作历史', 'pie-chart', 0);
INSERT INTO `gg_admin`. `sys_menu` VALUES (10, '2024-10-23 22:28:36.643', '2024-10-23 22:28:36.643', NULL, 0, 0, 'self', 'self', 1, 'view/self/self.vue', 4, '', 0, 0, '个人信息', 'message', 0);

-- ----------------------------
-- Records of sys_api
-- ----------------------------
INSERT INTO `gg_admin`. `sys_api` VALUES (1, '2024-11-07 10:55:55.993', '2024-11-07 10:55:55.993', NULL, 0, '租户', '', 'superAdmin', '');
INSERT INTO `gg_admin`. `sys_api` VALUES (2, '2024-11-07 10:55:47.456', '2024-11-07 10:55:47.456', NULL, 0, '菜单', '', 'superAdmin', '');
INSERT INTO `gg_admin`. `sys_api` VALUES (3, '2024-11-07 10:56:00.014', '2024-11-07 10:56:00.014', NULL, 0, 'api', '', 'superAdmin', '');
INSERT INTO `gg_admin`. `sys_api` VALUES (4, '2024-11-07 10:58:02.585', '2024-11-07 10:58:02.585', NULL, 1, '租户-create', '/admin-api/superAdmin/tenant/create', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (5, '2024-11-07 10:59:54.057', '2024-11-07 10:59:54.057', NULL, 1, '租户-delete', '/admin-api/superAdmin/tenant/delete', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (6, '2024-11-07 11:00:25.831', '2024-11-07 11:00:25.831', NULL, 1, '租户-update', '/admin-api/superAdmin/tenant/update', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (7, '2024-11-07 11:00:39.817', '2024-11-07 11:00:39.817', NULL, 1, '租户-get', '/admin-api/superAdmin/tenant/get', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (8, '2024-11-07 11:00:50.236', '2024-11-07 11:00:50.236', NULL, 1, '租户-page', '/admin-api/superAdmin/tenant/page', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (9, '2024-11-07 11:00:58.012', '2024-11-07 11:00:58.012', NULL, 1, '租户-list', '/admin-api/superAdmin/tenant/list', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (10, '2024-11-07 11:21:09.327', '2024-11-07 11:21:09.327', NULL, 2, '菜单-create', '/admin-api/superAdmin/menu/create', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (11, '2024-11-07 11:33:40.522', '2024-11-07 11:33:40.522', NULL, 2, '菜单-delete', '/admin-api/superAdmin/menu/delete', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (12, '2024-11-07 11:33:51.738', '2024-11-07 11:33:51.738', NULL, 2, '菜单-update', '/admin-api/superAdmin/menu/update', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (13, '2024-11-07 11:34:03.083', '2024-11-07 11:34:03.083', NULL, 2, '菜单-get', '/admin-api/superAdmin/menu/get', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (14, '2024-11-07 11:34:10.883', '2024-11-07 11:34:10.883', NULL, 2, '菜单-list', '/admin-api/superAdmin/menu/list', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (15, '2024-11-07 11:40:37.104', '2024-11-07 11:40:37.104', NULL, 3, 'api-create', '/admin-api/superAdmin/api/create', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (16, '2024-11-07 11:40:46.630', '2024-11-07 11:40:46.630', NULL, 3, 'api-delete', '/admin-api/superAdmin/api/delete', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (17, '2024-11-07 11:40:52.167', '2024-11-07 11:40:52.167', NULL, 3, 'api-update', '/admin-api/superAdmin/api/update', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (18, '2024-11-07 11:41:32.662', '2024-11-07 11:41:32.662', NULL, 3, 'api-get', '/admin-api/superAdmin/api/get', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (19, '2024-11-07 11:41:55.519', '2024-11-07 11:41:55.519', NULL, 3, 'api-list', '/admin-api/superAdmin/api/list', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (20, '2024-11-07 11:35:49.614', '2024-11-07 11:35:49.614', NULL, 3, 'api-父级-create', '/admin-api/superAdmin/api/createParent', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (21, '2024-11-07 11:40:08.425', '2024-11-07 11:40:08.425', NULL, 3, 'api-父级-list', '/admin-api/superAdmin/api/listParent', 'superAdmin', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (22, '2024-11-07 11:44:38.110', '2024-11-07 11:44:38.110', NULL, 0, '角色管理', '', '', '');
INSERT INTO `gg_admin`. `sys_api` VALUES (23, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-create', '/admin-api/sys/role/create', '角色-create', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (24, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-update', '/admin-api/sys/role/delete', '角色-update', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (25, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-delete', '/admin-api/sys/role/update', '角色-delete', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (26, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-get', '/admin-api/sys/role/get', '角色-get', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (27, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '角色-list', '/admin-api/sys/role/list', '角色-list', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (28, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取菜单列表', '/admin-api/superAdmin/menu/tenantList', '获取菜单列表', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (29, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取api列表', '/admin-api/superAdmin/api/tenantList', '获取api列表', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (30, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取-角色-菜单-权限列表', '/admin-api/sys/role/getMenu', '获取-角色-菜单-权限列表', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (31, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取-角色-菜单下的按钮权限', '/admin-api/sys/role/getMenuBtn', '获获取-角色-菜单下的按钮权限', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (32, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '获取-角色-api-权限列表', '/admin-api/sys/role/getApi', '获取-角色-api-权限列表', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (33, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '设置-角色-菜单权限', '/admin-api/sys/roleMenu/setRoleMenu', '设置-角色-菜单权限', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (34, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '设置-角色-菜单下的按钮权限', '/admin-api/sys/roleBtn/setRoleBtn', '设置-角色-菜单下的按钮权限', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (35, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 22, '设置-角色-api权限', '/admin-api/sys/roleApi/setRoleApi', '设置-角色-api权限', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (36, '2024-11-07 11:44:34.304', '2024-11-07 11:44:34.304', NULL, 0, '用户管理', '', '', '');
INSERT INTO `gg_admin`. `sys_api` VALUES (37, '2024-11-07 11:46:39.496', '2024-11-07 11:46:39.496', NULL, 36, 'user-create', '/admin-api/sys/user/create', 'user-create', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (38, '2024-11-07 11:46:49.275', '2024-11-07 11:46:49.275', NULL, 36, 'user-delete', '/admin-api/sys/user/delete', 'user-delete', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (39, '2024-11-07 11:47:01.100', '2024-11-07 11:47:01.100', NULL, 36, 'user-update', '/admin-api/sys/user/update', 'user-update', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (40, '2024-11-07 11:47:06.638', '2024-11-07 11:47:06.638', NULL, 36, 'user-get', '/admin-api/sys/user/get', 'user-get', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (41, '2024-11-07 11:47:15.046', '2024-11-07 11:47:15.046', NULL, 36, 'user-list', '/admin-api/sys/user/list', 'user-list', 'POST');
INSERT INTO `gg_admin`. `sys_api` VALUES (42, '2024-11-07 11:47:41.585', '2024-11-07 11:47:41.585', NULL, 36, 'user-resetPassword', '/admin-api/sys/user/resetPassword', 'user-resetPassword', 'POST');

-- ----------------------------
-- Records of casbin_rule
-- ----------------------------
INSERT INTO `gg_admin`. `casbin_rule` VALUES (1, '2024-11-09 18:27:37.900', NULL, NULL, 'g', '1', '1', '1', '', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (2, '2024-11-09 18:27:37.912', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/create', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (3, '2024-11-09 18:27:37.916', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/delete', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (4, '2024-11-09 18:27:37.923', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/update', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (5, '2024-11-09 18:27:37.928', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/get', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (6, '2024-11-09 18:27:37.931', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/page', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (7, '2024-11-09 18:27:37.935', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/tenant/list', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (8, '2024-11-09 18:27:37.938', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/create', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (9, '2024-11-09 18:27:37.941', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/delete', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (10, '2024-11-09 18:27:37.944', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/update', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (11, '2024-11-09 18:27:37.948', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/get', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (12, '2024-11-09 18:27:37.952', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/list', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (13, '2024-11-09 18:27:37.957', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/create', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (14, '2024-11-09 18:27:37.961', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/delete', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (15, '2024-11-09 18:27:37.965', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/update', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (16, '2024-11-09 18:27:37.968', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/get', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (17, '2024-11-09 18:27:37.971', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/list', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (18, '2024-11-09 18:27:37.974', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/createParent', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (19, '2024-11-09 18:27:37.978', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/listParent', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (20, '2024-11-09 18:27:37.981', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/create', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (21, '2024-11-09 18:27:37.984', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/delete', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (22, '2024-11-09 18:27:37.988', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/update', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (23, '2024-11-09 18:27:37.992', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/get', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (24, '2024-11-09 18:27:37.996', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/list', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (25, '2024-11-09 18:27:37.999', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/menu/tenantList', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (26, '2024-11-09 18:27:38.003', NULL, NULL, 'p', '1', '1', '/admin-api/superAdmin/api/tenantList', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (27, '2024-11-09 18:27:38.006', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getMenu', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (28, '2024-11-09 18:27:38.010', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getMenuBtn', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (29, '2024-11-09 18:27:38.013', NULL, NULL, 'p', '1', '1', '/admin-api/sys/role/getApi', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (30, '2024-11-09 18:27:38.017', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleMenu/setRoleMenu', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (31, '2024-11-09 18:27:38.020', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleBtn/setRoleBtn', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (32, '2024-11-09 18:27:38.024', NULL, NULL, 'p', '1', '1', '/admin-api/sys/roleApi/setRoleApi', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (33, '2024-11-09 18:27:38.029', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/create', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (34, '2024-11-09 18:27:38.035', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/delete', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (35, '2024-11-09 18:27:38.039', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/update', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (36, '2024-11-09 18:27:38.043', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/get', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (37, '2024-11-09 18:27:38.046', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/list', 'POST', '', '');
INSERT INTO `gg_admin`. `casbin_rule` VALUES (38, '2024-11-09 18:27:38.049', NULL, NULL, 'p', '1', '1', '/admin-api/sys/user/resetPassword', 'POST', '', '');