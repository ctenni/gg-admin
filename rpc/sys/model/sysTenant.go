package model

/*
租户

	`name` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci,
	`code` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci,
	`area_id` bigint DEFAULT NULL,
	`addr` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci,
*/
type SysTenant struct {
	BmsBaseModel
	Name     string     `json:"name" gorm:"type:varchar(255);not null;comment:租户名称;"`
	Code     string     `json:"code" gorm:"type:varchar(255);not null;unique;comment:租户代码;"`
	AreaID   int64      `json:"areaId" gorm:"not null;comment:地区id;"`
	Addr     string     `json:"addr" gorm:"type:varchar(255);not null;comment:地址;"`
	SysRoles []*SysRole `json:"sysRoles" gorm:"-:migration;foreignKey:TenantID;References:ID;"`
}

func (r SysTenant) TableName() string {
	return "sys_tenant"
}
func (r SysTenant) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '租户表'"
}
