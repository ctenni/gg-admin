package model

type SysRoleBtns struct {
	BmsBaseModel
	RoleID int64 `json:"roleId" gorm:"comment:角色ID"`
	MenuID int64 `json:"menuId" gorm:"comment:菜单ID"`
	BtnID  int64 `json:"btnId" gorm:"comment:按钮ID"`
}

func (m SysRoleBtns) TableName() string {
	return "sys_role_btns"
}

func (r SysRoleBtns) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色-按钮表'"
}
