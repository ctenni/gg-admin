package model

import (
	"time"
)

type SysUser struct {
	BmsBaseModel
	ID           int64  `json:"id" gorm:"primaryKey;autoIncrement:true;comment:主键ID"`
	Mobile       string `json:"mobile"  gorm:"size:11;comment:用户手机号/账号;"`
	Password     string `json:"-"  gorm:"size:255;comment:用户登录密码"`
	SysType      int64  `json:"sysType" gorm:"type:int(1);comment:系统类型 1平台管理 2商家 3用户;"`
	OpenID       string `json:"openID" gorm:"size:255;comment:用户唯一标识 OpenID"`
	SessionKey   string `json:"sessionKey" gorm:"size:255;comment:会话密钥"`
	UnionID      string `json:"unionID"  gorm:"size:255;comment:用户在微信开放平台账号下的唯一标识UnionID（若当前小程序已绑定到微信开放平台账号"`
	IsFirstLogin int64  `json:"isFirstLogin" gorm:"type:int(1);default:1;comment:是否首次登录 1是 2否"`
	Status       int64  `json:"status" gorm:"type:int(1);default:1;comment:用户是否被冻结 1正常 2冻结"`
	DeptID       int64  `json:"deptId" gorm:"comment:部门id"`
	Remark       string `json:"remark" gorm:"size:255;comment:备注信息"`

	LoginTime    *time.Time `json:"loginTime" gorm:"comment:登录时间"`
	LoginIp      string     `json:"loginIp" gorm:"size:64;comment:登录ip"`
	LoginOs      string     `json:"loginOs" gorm:"size:64;comment:登录os"`
	LoginBrowser string     `json:"loginBrowser" gorm:"size:64;comment:登录浏览器"`
	CreatedBy    string     `json:"createdBy" gorm:"size:50;comment:创建者"`
	UpdatedBy    string     `json:"updatedBy" gorm:"size:50;comment:更新者"`
	IsDeleted    int64      ` json:"isDeleted" gorm:"column:is_deleted;not null;comment:是否删除  0：否  1：是" json:"is_deleted"` // 是否删除  0：否  1：是

	//SysUserInfo SysUserInfo `json:"SysUserInfo" gorm:"foreignKey:UserID;references:ID;comment:用户信息"`
}

/*
 1. 手机号+用户类型区分 用户的各个平台的类型
    1.1 13000000001+1登录平台端；是首次登录，提示用户设置密码
    1.2 登录商家端时 13000000001+2；是首次登录，提示用户设置密码。
    1.2 登录用户端时 13000000001+3；其再登录小程序，授权获取到用户手机号，则与后台的通过13000000001+3匹配数据，如果没有则创建1条数据，这时候是首次登录，提示用户设置密码。
 2. 如果用户手机号验证码首次登录，则提示用户设置密码。这个时候用户登录小程序，用户没有授权手机号。后台拿到用户的openId，无法与之前的web端的用户信息匹配。
    1.1 目前建议小程序登录的时候，让用户授权获取手机号。否则无法关联其他端的用户信息
 3. 如果后期小程序绑定微信开放平台账号，则通过code从微信可以获取到openID、UnionID
*/
func (m SysUser) TableName() string {
	return "sys_user"
}
func (r SysUser) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '用户表'"

}

type UserJwtInfo struct {
	ID         int64  `json:"id"`
	Mobile     string `json:"mobile"`
	Status     int64  `json:"status"`
	Roles      string `json:"roles"`
	SysType    int64  `json:"sysType"`
	TenantID   int64  `json:"tenantId"`
	TenantName string `json:"tenantName"`
}

const (
	//SysType常量
	SysTypePlatform int64 = 1
	SysTempBusiness int64 = 2
	SysTypeUser     int64 = 3
	//是否是首次登录常量
	IsFirstLoginYes int64 = 1
	IsFirstLoginNo  int64 = 2
	//用户状态常量
	UserStatusNormal int64 = 1
	UserStatusFrozen int64 = 2
)
