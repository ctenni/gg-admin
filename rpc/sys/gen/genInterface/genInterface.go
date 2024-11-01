package genInterface

import (
	"gorm.io/gen"
)

/*
gen的动态sql
R 操作
1.GetByID
 1.1 虽然gen生成的代码中使用的是gorm的Raw函数，但是对于数据库来说可以不添加hook中的租户id，也可以确保获取数据的唯一性、隔离性
2.其他查询暂时不建议使用gen生成动态语句

C U D 操作
1.所有操作可以使用
1.使用dynamic，interface生成可以使gorm的hook生效

*/
//基础dynamic interface
type QuerierBase interface {
	//根据id查询

	//select * from @@table where id = @id
	GetByID(id int64) (gen.T, error)
	//真实删除

	//delete from @@table where id = @id
	DeleteRealByID(id int64) error
}

// SysUser
type QuerierForSysUser interface {
	////select * from @@table where mobile = @mobile
	//GetByMobile(mobile string) (gen.T, error)
	////根据手机号 sysType查询
	//
	////select * from @@table where mobile = @mobile and sys_type = @sysType
	//GetByMobileSysType(mobile string, sysType int64) (gen.T, error)
	////根据OpenID查询
	//
	////select * from @@table where open_id = @openID
	//GetByOpenID(openID string) (gen.T, error)
}

// SysUserInfo
type QuerierForSysUserInfo interface {
	//根据userID获取用户信息

	////select * from @@table where user_id = @userID
	//GetByuserID(userID int64) (gen.T, error)
}

// SysUserTenent
type QuerierForSysUserTenent interface {
	//根据userID获取用户学校信息

	////select * from @@table where user_id = @userID
	//GetByUserID(userID int64) (gen.T, error)

	////select * from @@table where tenant_id = @tenantID
	//GetByTenantID(tenantID int64) ([]gen.T, error)
}

// SysAdminTenant
type QuerierForSysAdminTenant interface {
	//根据userID获取用户学校信息

	////select * from @@table where user_id = @userID
	//GetByUserID(userID int64) (gen.T, error)

	////select * from @@table where tenant_id = @tenantID
	//GetByTenantID(tenantID int64) ([]gen.T, error)
}

type QuerierForSysMenuBtns interface {
	//delete from @@table where menu_id is null
	DeleteRealMenuIDNoExist() error
}
