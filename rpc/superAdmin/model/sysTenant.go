package model

type SysTenant struct {
	GGABaseModel
	Name string `json:"name" gorm:"type:varchar(255);not null;comment:租户名称;"`
}

func (r SysTenant) TableName() string {
	return "sys_tenant"
}
func (r SysTenant) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '租户表'"
}
