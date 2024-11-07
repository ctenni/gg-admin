package model

type SysUserInfo struct {
	BaseTenantModel
	UserID            int64  `json:"userId" gorm:"comment:userID"`
	Nickname          string `json:"nickname" gorm:"comment:用户昵称"`                                                                           // 用户昵称
	MobileCountryCode string `json:"mobileCountryCode"  gorm:"size:255;default:86;comment:手机号国家代码"`                                          // 手机号国家代码
	Email             string `json:"email,omitempty"  gorm:"size:255;comment:用户邮箱"`                                                          // 用户邮箱
	Age               int64  `json:"age,omitempty"  gorm:"type:int(3);comment:年龄"`                                                           // 年龄
	Sex               int64  `json:"sex,omitempty"  gorm:"type:int(1);comment:性别 1女 2男"`                                                     // 性别 1 女 2 男
	Avatar            string `json:"avatar,omitempty" gorm:"size:255;default:https://dummyimage.com/200x200/1f75ab/ffffff.png;comment:用户头像"` // 用户头像
}

func (r SysUserInfo) TableName() string {
	return "sys_user_info"
}
func (r SysUserInfo) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '用户信息表'"
}
