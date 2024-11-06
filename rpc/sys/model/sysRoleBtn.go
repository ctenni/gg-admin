package model

type SysRoleBtn struct {
	GGABaseModel
	RoleID   int64 `json:"roleId" gorm:"comment:角色ID;uniqueIndex:un_roleid_btnid;"`
	MenuID   int64 `json:"menuId" gorm:"comment:菜单ID"`
	BtnID    int64 `json:"btnId" gorm:"comment:按钮ID;uniqueIndex:un_roleid_btnid;"`
	TenantID int64 `json:"tenantId" gorm:";comment:用户所属租户id"`
}

func (m SysRoleBtn) TableName() string {
	return "sys_role_btn"
}

func (r SysRoleBtn) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色-按钮表'"
}
