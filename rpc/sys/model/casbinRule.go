package model

type CasbinRule struct {
	GGABaseModel
	Ptype string `json:"ptype" gorm:"column:ptype;comment:策略类型"`
	V0    string `json:"v0" gorm:"column:v0;comment:g/role p/domain"`
	V1    string `json:"v1" gorm:"column:v1;comment:g/domain p/data"`
	V2    string `json:"v2" gorm:"column:v2;comment:p/method"`
	V3    string `json:"v3" gorm:"column:v3;comment:权限"`
	V4    string `json:"v4" gorm:"column:v4;comment:权限"`
	V5    string `json:"v5" gorm:"column:v5;comment:权限"`
}

func (r CasbinRule) TableName() string {
	return "casbin_rule"
}
func (r CasbinRule) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment 'casbin_rule 规则表'"
}
