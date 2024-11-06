package svc

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"gg-admin/rpc/superAdmin/internal/config"
	"gg-admin/rpc/sys/client/sysroleservice"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"strings"
	"time"
)

type ServiceContext struct {
	Config         config.Config
	Db             *gorm.DB
	CustomRedis    *CustomRedis
	SysRoleService sysroleservice.SysRoleService
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := initMysqlDb(c.Mysql)
	redisClient := initRedisCache(c)
	query.SetDefault(db)

	sysClient := zrpc.MustNewClient(c.SysRpc)
	return &ServiceContext{
		Config:         c,
		Db:             db,
		CustomRedis:    redisClient,
		SysRoleService: sysroleservice.NewSysRoleService(sysClient),
	}
}

type CustomRedis struct {
	Redis     *redis.Redis
	KeyExpire int
}

func initMysqlDb(c config.MySQLConf) *gorm.DB {
	//dsn := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?charset=%v&parseTime=%v&loc=%v",
	//	c.Mysql.Username, c.Mysql.Password, c.Mysql.Ip, c.Mysql.MysqlPort, c.Mysql.DbName, c.Mysql.Charset, c.Mysql.ParseTime, c.Mysql.Loc)
	dialector := mysql.New(mysql.Config{
		DSN:                       c.DS,  // data source name
		DefaultStringSize:         256,   // default size for string fields
		DisableDatetimePrecision:  true,  // disable datetime precision, which not supported before MySQL 5.6
		DontSupportRenameIndex:    true,  // drop & create when rename index, rename index not supported before MySQL 5.7, MariaDB
		DontSupportRenameColumn:   true,  // `change` when rename column, rename column not supported before MySQL 8, MariaDB
		SkipInitializeWithVersion: false, // auto configure based on currently MySQL version
	})

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer（日志输出的目标，前缀和日志包含的内容——译者注）
		logger.Config{
			SlowThreshold:             time.Duration(c.SlowThresholdMillisecond) * time.Millisecond, // 慢 SQL 阈值
			LogLevel:                  logger.LogLevel(c.LogLevel),                                  // 日志级别
			IgnoreRecordNotFoundError: true,                                                         // 忽略ErrRecordNotFound（记录未找到）错误
			Colorful:                  true,                                                         // 禁用彩色打印
		},
	)
	option := &gorm.Config{
		//禁用默认全局事务
		SkipDefaultTransaction: true,
		//开启预编译sql
		PrepareStmt: true,
		Logger:      newLogger,
	}

	mysqlDb, err := gorm.Open(dialector, option)
	if err != nil {
		logx.Must(err)
	}
	sqlMysqlDb, err := mysqlDb.DB()
	if err != nil {
		logx.Must(err)
	}
	sqlMysqlDb.SetMaxOpenConns(c.MaxOpenConns)
	sqlMysqlDb.SetMaxIdleConns(c.MaxIdleConns)
	sqlMysqlDb.SetConnMaxIdleTime(time.Second * time.Duration(c.ConnMaxIdleTime))
	sqlMysqlDb.SetConnMaxLifetime(time.Second * time.Duration(c.ConnMaxLifetime))

	logx.Infof("%+v", sqlMysqlDb.Stats())
	logx.Infof("DB Initialized.")

	//mysqlDb.Callback().Create().Before("gorm:create").Register("tenant_id_hook", TenantIdCreateHook())
	//mysqlDb.Callback().Query().Before("gorm:query").Register("tenant_id_hook", TenantIdQueryUpdateDeleteHook())
	//mysqlDb.Callback().Update().Before("gorm:update").Register("tenant_id_hook", TenantIdQueryUpdateDeleteHook())
	//mysqlDb.Callback().Delete().Before("gorm:delete").Register("tenant_id_hook", TenantIdQueryUpdateDeleteHook())
	//mysqlDb.Callback().Raw().Before("gorm:raw").Register("tenant_id_hook", TenantIdRawHook())

	return mysqlDb
}

func initRedisCache(c config.Config) (rc *CustomRedis) {
	rc = &CustomRedis{}
	newRedis := redis.MustNewRedis(c.CustomRedis.RedisConf)

	if !newRedis.Ping() {
		logx.Must(errorx.REDIS_LINK_DATA_ERROR)
		return nil
	}
	rc.Redis = newRedis
	rc.KeyExpire = c.CustomRedis.KeyExpire
	return
}

func TenantIdCreateHook() func(db *gorm.DB) {
	return func(db *gorm.DB) {
		if db.Statement.Context != nil {
			//从上下文中获取学校ID
			tenantID := db.Statement.Context.Value("tenantID")
			if tenantID == nil {
				tenantID = 0
			}
			logx.Debug("【GRPC-TenantIdCreateHook】 tenantID ", tenantID)
			if tenantID != nil {
				db.Statement.SetColumn("tenant_id", tenantID)
			}
		} else {
			logx.Error("【GRPC-TenantIdHook】 db.Statement.Context nil")
		}
	}
}
func TenantIdQueryUpdateDeleteHook() func(db *gorm.DB) {
	return func(db *gorm.DB) {
		if db.Statement.Context != nil {
			//从上下文中获取学校ID
			tenantID := db.Statement.Context.Value("tenantID")
			if tenantID == nil {
				tenantID = 0
			}
			logx.Debug("【GRPC-TenantIdQueryUpdateDeleteHook】 tenantID ", tenantID)
			if tenantID != nil {
				// 遍历当前的 where 子句，检查是否已经包含 tenant_id,避免分页查询时，统计sql执行之后，重复添加
				hasTenantID := false
				whereClause, ok := db.Statement.Clauses["WHERE"]
				if ok && whereClause.Expression != nil {
					for _, cond := range db.Statement.Clauses["WHERE"].Expression.(clause.Where).Exprs {
						if eq, ok := cond.(clause.Eq); ok {
							logc.Debug(context.Background(), "eq.Column", eq.Column)
							// 对 eq.Column 进行类型断言为 clause.Column
							if column, ok := eq.Column.(clause.Column); ok {
								if column.Name == "tenant_id" {
									hasTenantID = true
									break
								}
							}
						}
					}
				}
				if !hasTenantID {
					db.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
						clause.Eq{Column: clause.Column{Table: db.Statement.Table, Name: "tenant_id"}, Value: tenantID},
					}})
				}
				//db.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
				//	clause.Eq{Column: clause.Column{Table: db.Statement.Table, Name: "tenant_id"}, Value: tenantID},
				//}})
			}
		} else {
			logx.Debug("【GRPC-TenantIdHook】 db.Statement.Context nil")
		}
	}
}
func TenantIdRawHook() func(db *gorm.DB) {
	return func(db *gorm.DB) {
		if db.Statement.Context != nil {
			//从上下文中获取学校ID
			tenantID := db.Statement.Context.Value("tenantID")
			if tenantID == nil {
				tenantID = 0
			}
			logx.Debug("【GRPC-TenantIdRawHook】 tenantID ", tenantID)
			if tenantID != nil {
				if strings.Index(strings.ToLower(db.Statement.SQL.String()), "where") > 0 {
					//将条件紧跟到where的后边
					sql := db.Statement.SQL.String()
					sql = strings.Replace(sql, "where", fmt.Sprintf(" where tenant_id = %d and ", tenantID), 1)
					db.Statement.SQL.Reset()
					db.Statement.SQL.WriteString(sql)
				} else {
					db.Statement.SQL.WriteString(fmt.Sprintf(" where tenant_id = %d ", tenantID))

				}
			}
		} else {
			logx.Debug("【GRPC-TenantIdHook】 db.Statement.Context nil")
		}
	}
}
