package model

/*
ALTER TABLE `gg_admin`.`casbin_rule` MODIFY COLUMN `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '更新时间' AFTER `created_at`
ALTER TABLE `gg_admin`.`casbin_rule` MODIFY COLUMN `updated_at` datetime(3) DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间' AFTER `created_at`

g,userID,roleID,TenantID
p,RoleID,TenantID,URL,Method
*/
type CasbinRule struct {
	BaseModel
	Ptype string `json:"ptype" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:策略类型 g p"`
	V0    string `json:"v0" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:g/role p/domain"`
	V1    string `json:"v1" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:g/domain p/data"`
	V2    string `json:"v2" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:p/method"`
	V3    string `json:"v3" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:权限"`
	V4    string `json:"v4" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:权限"`
	V5    string `json:"v5" gorm:"size:109;uniqueIndex:casbin_unique_index;comment:权限"`
}

func (r CasbinRule) TableName() string {
	return "casbin_rule"
}
func (r CasbinRule) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment 'casbin_rule 规则表'"
}
