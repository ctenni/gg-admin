// configuration.go
package main

import (
	"gg-admin/rpc/sys/gen/genInterface"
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

	g.ApplyInterface(func(genInterface.QuerierBase) {},
		model.SysArea{},
		model.SysMenu{},
		model.SysMenuBtn{},
		model.SysRole{},
		model.SysRoleBtn{},
		model.SysRoleMenu{},
		model.SysUser{},
		model.SysUserInfo{},
		model.SysTenant{},
		model.SysUserRole{},
		model.SysUserToken{},
	)

	//sysUser表
	g.ApplyBasic(model.SysUser{}, model.SysUserInfo{}, model.SysRole{}, model.SysTenant{}, model.SysUserToken{})

	//SysMenu
	g.ApplyBasic(model.SysMenu{}, model.SysMenuBtn{})

	//SysMenuBtns
	g.ApplyInterface(func(genInterface.QuerierForSysMenuBtns) {}, model.SysMenuBtn{})

	//SysRole
	/*
		SysMenus      []*SysMenu    `json:"sysMenus" gorm:"-:migration;many2many:sys_role_menu;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:MenuID"`
		SysUsers      []*SysUser    `json:"sysUsers" gorm:"-:migration;many2many:sys_user_role;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:UserID"`
		SysMenuBtns   []*SysMenuBtn
	*/
	g.ApplyBasic(model.SysRole{}, model.SysMenu{}, model.SysUser{}, model.SysMenuBtn{})

	//SysTenant
	g.ApplyBasic(model.SysTenant{}, model.SysRole{})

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
		func(querier genInterface.QuerierBase) {},
		model.SysUser{},
		g.GenerateModel("sys_tenant"),
	)
}
