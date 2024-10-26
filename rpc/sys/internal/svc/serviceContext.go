package svc

import (
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

type ServiceContext struct {
	Config      config.Config
	JWT         JwtAuthConf
	Db          *gorm.DB
	CustomRedis *CustomRedis
}

type JwtAuthConf struct {
	AccessSecret string
	AccessExpire int64
}

type CustomRedis struct {
	Redis     *redis.Redis
	KeyExpire int
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := initMysqlDb(c.Mysql)
	redisClient := initRedisCache(c)
	query.Use(db)
	return &ServiceContext{
		Config:      c,
		CustomRedis: redisClient,
	}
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
