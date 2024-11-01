package model

import (
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"log"
	"os"
	"testing"
	"time"
)

/*
*
结构体生成表格
*/
func Test_gormStruct2Table(t *testing.T) {
	dsn := "gg_admin:gg_admin@tcp(192.168.0.10)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer（日志输出的目标，前缀和日志包含的内容——译者注）
		logger.Config{
			SlowThreshold:             time.Millisecond,   // 慢 SQL 阈值
			LogLevel:                  logger.LogLevel(4), // 日志级别 # 1 Silent 2 Error 3 Warn 4 Info
			IgnoreRecordNotFoundError: true,               // 忽略ErrRecordNotFound（记录未找到）错误
			Colorful:                  true,               // 禁用彩色打印
		},
	)

	mysqlDb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			//单数表名
			SingularTable: true,
		},
		//禁用默认全局事务
		SkipDefaultTransaction: true,
		//开启预编译sql
		PrepareStmt: true,
		Logger:      newLogger,
	})
	if err != nil {
		logx.Errorf("【DB-Init】连接数据库失败，请检查配置信息！%e", err)
	}

	// 测试 根据struct生成表
	init_table_gorm(mysqlDb)
}
func init_table_gorm(db *gorm.DB) {
	//同步表结构

	db.AutoMigrate(&SysUser{})
	m1 := new(SysUser)
	db.Exec(m1.TableComment())

	db.AutoMigrate(&SysUserInfo{})
	m2 := new(SysUserInfo)
	db.Exec(m2.TableComment())

	db.AutoMigrate(&SysTenant{})
	m3 := new(SysTenant)
	db.Exec(m3.TableComment())

	db.AutoMigrate(&SysUserTenant{})
	m4 := new(SysUserTenant)
	db.Exec(m4.TableComment())

	db.AutoMigrate(&SysTenant{})
	m5 := new(SysTenant)
	db.Exec(m5.TableComment())

	db.AutoMigrate(&SysAdminTenant{})
	m6 := new(SysAdminTenant)
	db.Exec(m6.TableComment())

	db.AutoMigrate(&SysMenu{})
	m7 := new(SysMenu)
	db.Exec(m7.TableComment())

	db.AutoMigrate(&SysRole{})
	m8 := new(SysRole)
	db.Exec(m8.TableComment())

	db.AutoMigrate(&SysRoleMenu{})
	m9 := new(SysRoleMenu)
	db.Exec(m9.TableComment())

	db.AutoMigrate(&SysMenuBtns{})
	m10 := new(SysMenuBtns)
	db.Exec(m10.TableComment())

	db.AutoMigrate(&SysUserRole{})
	m11 := new(SysUserRole)
	db.Exec(m11.TableComment())

	db.AutoMigrate(&SysRoleBtns{})
	m12 := new(SysRoleBtns)
	db.Exec(m12.TableComment())

}
