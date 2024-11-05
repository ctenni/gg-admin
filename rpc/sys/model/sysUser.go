package model

import (
	"time"
)

type SysUser struct {
	BmsBaseModel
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

	LoginTime       *time.Time `json:"loginTime" gorm:"comment:登录时间"`
	LoginIp         string     `json:"loginIp" gorm:"size:64;comment:登录ip"`
	LoginOs         string     `json:"loginOs" gorm:"size:64;comment:登录os"`
	LoginBrowser    string     `json:"loginBrowser" gorm:"size:64;comment:登录浏览器"`
	CreatedBy       string     `json:"createdBy" gorm:"size:50;comment:创建者"`
	UpdatedBy       string     `json:"updatedBy" gorm:"size:50;comment:更新者"`
	IsDeleted       int64      ` json:"isDeleted" gorm:"column:is_deleted;not null;comment:是否删除 1：是 2：否  " json:"is_deleted"` // 是否删除  2：否  1：是
	TenantID        int64      ` json:"tenantId" gorm:"column:tenant_id;comment:用户所属租户id"`
	CurrentRoleID   int64      ` json:"currentRoleID" gorm:"column:role_id;comment:当前角色ID,多角色切换时修改此值"`
	CurrentTenantID int64      ` json:"currentTenantID" gorm:"column:tenant_code;comment:当前租户ID,多角色切换时,角色归属的租户"`

	//SysUserInfo SysUserInfo `json:"sysUserInfo" gorm:"-;foreignKey:UserID;references:ID;comment:用户信息"`
	SysUserInfo   *SysUserInfo    `json:"sysUserInfo" gorm:"-:migration;foreignKey:UserID;references:ID;comment:用户信息"`
	SysRoles      []*SysRole      `json:"sysRoles" gorm:"-:migration;many2many:sys_user_role;foreignKey:ID;joinForeignKey:UserID;References:ID;JoinReferences:RoleID;comment:用户角色列表"`
	SysTenants    []*SysTenant    `json:"sysTenants" gorm:"-:migration;many2many:sys_user_tenant;foreignKey:ID;joinForeignKey:UserID;References:ID;JoinReferences:TenantCode;comment:用户租户列表(数据权限范围)"`
	SysUserTokens []*SysUserToken `json:"sysUserTokens" gorm:"-:migration;foreignKey:UserID;references:ID;comment:用户token列表"`
}

// TableName /*
func (m SysUser) TableName() string {
	return "sys_user"
}
func (r SysUser) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '用户表'"

}

const (
	//SysType常量
	SysTypePlatform int64 = 1
	SysTypeBusiness int64 = 2
	SysTypeUser     int64 = 3
	//是否是首次登录常量
	IsFirstLoginYes int64 = 1
	IsFirstLoginNo  int64 = 2
	//用户状态常量
	UserStatusNormal int64 = 1
	UserStatusFrozen int64 = 2
)
