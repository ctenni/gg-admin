package model

type SysUserRole struct {
	BaseTenantModel
	RoleID int64 `json:"roleId" gorm:"comment:角色ID"`
	UserID int64 `json:"userId" gorm:"comment:用户ID"`
}

func (m *SysUserRole) TableName() string {
	return "sys_user_role"
}

func (r SysUserRole) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色表'"
}
