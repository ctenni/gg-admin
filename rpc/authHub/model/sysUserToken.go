package model

type SysUserToken struct {
	BaseTenantModel
	UserID    int64  `json:"userId" gorm:"column:user_id;comment:用户id"`
	Token     string `json:"token" gorm:"size:4000;column:token;comment:token"`
	TokenType int64  `json:"tokenType" gorm:"default:1;column:token_type;comment:token类型 1 jwt"`
	Exp       int64  `json:"exp" gorm:"column:exp;comment:过期时间"`
	Iat       int64  `json:"iat" gorm:"column:iat;comment:签发时间"`
	Status    int64  `json:"status" gorm:"default:1;column:status;comment:状态 1 正常 2 冻结"`
}

func (m SysUserToken) TableName() string {
	return "sys_user_token"
}
func (r SysUserToken) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '用户token表'"

}

const (
	SysUserTokenStatusNomal = iota + 1
	SysUserTokenStatusFrozen
)
