package model

type SysUserTenant struct {
	BmsBaseModel
	ID       int64 `json:"id"`
	UserId   int64 `json:"userId"`
	TenantId int64 `json:"tenantId"`
}

func (r SysUserTenant) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '用户-租户-关联表'"
}
func (r SysUserTenant) TableName() string {
	return "sys_user_tenant"
}
