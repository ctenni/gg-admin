package model

type SysUserToken struct {
	BmsBaseModel
	UserID    int64  `json:"userId" gorm:"column:user_id;comment:用户id"`
	Token     string `json:"token" gorm:"size:500;column:token;comment:token"`
	TokenType int64  `json:"tokenType" gorm:"default:1;column:token_type;comment:token类型 1 jwt"`
}

// TableName /*
func (m SysUserToken) TableName() string {
	return "sys_user_token"
}
func (r SysUserToken) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '用户token表'"

}
