package model

type SysRoleMenu struct {
	BaseTenantModel
	RoleID int64 `json:"roleId" gorm:"comment:角色ID;uniqueIndex:un_roleid_menuid;"`
	MenuID int64 `json:"menuId" gorm:"comment:菜单ID;uniqueIndex:un_roleid_menuid;"`
}

func (m SysRoleMenu) TableName() string {
	return "sys_role_menu"
}

func (r SysRoleMenu) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色-按钮表'"
}
