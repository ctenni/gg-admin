package model

type SysUserTenant struct {
	BmsBaseModel
	UserID   int64 `json:"userId"`
	TenantID int64 `json:"tenantId"`
	//SysTenant SysTenant `json:"sysTenant" gorm:"-;foreignKey:TenantID;comment:租户信息;"`
	SysTenant *SysTenant `json:"sysTenant" gorm:"-:migration;foreignKey:TenantID;comment:租户信息;"`
}

func (r SysUserTenant) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '用户-租户-关联表'"
}
func (r SysUserTenant) TableName() string {
	return "sys_user_tenant"
}
