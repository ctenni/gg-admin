package model

type SysRoleMenu struct {
	BmsBaseModel
	RoleID int64 `json:"roleId" gorm:"comment:角色ID"`
	MenuID int64 `json:"menuId" gorm:"comment:菜单ID"`
}

func (m *SysRoleMenu) TableName() string {
	return "sys_role_menu"
}

func (r SysRoleMenu) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色菜单表'"
}
