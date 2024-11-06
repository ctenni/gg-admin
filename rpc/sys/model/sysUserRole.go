package model

type SysUserRole struct {
	GGABaseModel
	RoleID   int64 `json:"roleId" gorm:"comment:角色ID"`
	UserID   int64 `json:"userId" gorm:"comment:用户ID"`
	TenantID int64 `json:"tenantId" gorm:";comment:用户所属租户id"`
}

func (m *SysUserRole) TableName() string {
	return "sys_user_role"
}

func (r SysUserRole) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色表'"
}
