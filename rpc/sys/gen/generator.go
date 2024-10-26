// configuration.go
package main

import (
	"gg-admin/rpc/sys/model"
	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func main() {
	// Initialize the generator with configuration
	g := gen.NewGenerator(gen.Config{
		OutPath:       "./gen/query",                                                      // output directory, default value is ./query
		Mode:          gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
		FieldNullable: true,
	})

	//var dsn = "root:oMbPi5munxCsBSsiLoPV@tcp(110.41.179.89:3306)/zero-sys?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai"
	dsn := "gg_admin:gg_admin@tcp(192.168.0.10)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
	// Initialize a *gorm.DB instance
	db, _ := gorm.Open(mysql.Open(dsn))

	// Use the above `*gorm.DB` instance to initialize the generator,
	// which is required to generate structs from db when using `GenerateModel/GenerateModelAs`
	g.UseDB(db)

	//通过struct生成 DAO interface
	generateFromStruct(g)

	//通过table生成 DAO interface
	//generateFromTable()

	//通过struct和table生成 DAO interface
	//genarateFromStructAndTable()

	// Execute the generator
	g.Execute()
}

/*
通过struct生成 DAO interface
*/
func generateFromStruct(g *gen.Generator) {
	//通过struct生成 DAO interface
	//g.ApplyBasic(model.SysTenant{})
	//生成带dynamic sql interface func 的DAO
	g.ApplyInterface(func(querier QuerierBase) {}, model.SysUser{})
	g.ApplyInterface(func(querier QuerierForUser) {}, model.SysUser{})

	//userInfo表
	g.ApplyInterface(func(querier QuerierBase) {}, model.SysUserInfo{})
	g.ApplyInterface(func(querier QuerierForUesrInfo) {}, model.SysUserInfo{})

}

/*
通过table生成 DAO interface
*/
func generateFromTable(g *gen.Generator) {
	//通过table生成 DAO interface
	g.ApplyBasic(
		//g.GenerateModel("sys_dept"),
		//g.GenerateModel("sys_dict_type"),
		//g.GenerateModel("sys_dict_item"),
		//g.GenerateModel("sys_post"),
		//g.GenerateModel("sys_user_post"),
		//g.GenerateModel("sys_operate_log"),
		//g.GenerateModel("sys_login_log"),
		//g.GenerateModel("sys_menu"),
		//g.GenerateModel("sys_role"),
		//g.GenerateModel("sys_role_menu"),
		g.GenerateModel("sys_user"),
		//g.GenerateModel("sys_post"),
		//g.GenerateModel("sys_user_role"),
	)
}

/*
通过struct和table生成 DAO interface
*/
func genarateFromStructAndTable(g *gen.Generator) {
	//嵌入dynamic sql interface func
	//struct和table同时生成 DAO interface
	g.ApplyInterface(
		func(querier QuerierBase) {},
		model.SysUser{},
		g.GenerateModel("sys_tenant"),
	)
}

/*
gen的动态sql
*/
type QuerierBase interface {
	//根据id查询
	//select * from @@table where id = @id
	GetByID(id int64) (gen.T, error)
	//真实删除
	//delete from @@table where id = @id
	DeleteRealByID(id int64) error
}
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

type QuerierForUesrInfo interface {
	//根据userID获取用户信息
	//select * from @@table where user_id = @userID
	GetByuserID(userID int64) (gen.T, error)
}
