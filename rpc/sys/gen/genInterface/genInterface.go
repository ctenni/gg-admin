package genInterface

import (
	"gorm.io/gen"
)

/*
gen的动态sql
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

// 用户相关
type QuerierForUser interface {
	//根据手机号查询

	//select * from @@table where mobile = @mobile
	GetByMobile(mobile string) (gen.T, error)
	//根据手机号 sysType查询

	//select * from @@table where mobile = @mobile and sys_type = @sysType
	GetByMobileSysType(mobile string, sysType int64) (gen.T, error)
	//根据OpenID查询

	//select * from @@table where open_id = @openID
	GetByOpenID(openID string) (gen.T, error)
}

// 用户信息相关
type QuerierForUesrInfo interface {
	//根据userID获取用户信息

	//select * from @@table where user_id = @userID
	GetByuserID(userID int64) (gen.T, error)
}

// 用户学校关联信息相关
type QuerierForUserTenent interface {
	//根据userID获取用户学校信息

	//select * from @@table where user_id = @userID
	GetByUserID(userID int64) (gen.T, error)
}
