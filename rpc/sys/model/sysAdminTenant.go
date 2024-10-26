package model

/*
租户-管理员关联表
*/
type SysAdminTenant struct {
	BmsBaseModel
	ID       int64 `json:"id" gorm:"primaryKey;comment:租户id;"`
	UserID   int64 `json:"userId" gorm:"not null;comment:管理员用户id;"`
	TenantID int64 `json:"tenantId" gorm:"not null;comment:租户id;"`
	//SysTenant SysTenant `json:"tenant" gorm:"foreignKey:TenantID;comment:租户信息;"`
}

func (r SysAdminTenant) TableName() string {
	return "sys_admin_tenant"
}
func (r SysAdminTenant) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '管理员-租户-关联表'"
}
