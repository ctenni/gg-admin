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

type QuerierForSysMenuBtns interface {
	//delete from @@table where menu_id is null
	DeleteRealMenuIDNoExist() error
}
