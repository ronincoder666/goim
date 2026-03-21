package svc

import (
	models "github.com/ronincoder666/goim/user/models-gorm"
	"github.com/ronincoder666/goim/user/rpc/internal/config"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"time"
)

type ServiceContext struct {
	Config config.Config

	// 用户数据模型
	UserTestModel models.UserTestModel
}

//func NewServiceContext(c config.Config) *ServiceContext {
//	// 创建数据库连接
//	sqlConn := sqlx.NewMysql(c.Mysql.DataSource)
//	return &ServiceContext{
//		Config:        c,
//		UserTestModel: models.NewUserTestModel(sqlConn, c.Cache),
//	}
//}

// 创建gorm版本的ServiceContext
func NewServiceContext(c config.Config) *ServiceContext {
	gormBD, err := gorm.Open(mysql.Open(c.Mysql.DataSource), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",   // 表名前缀
			SingularTable: true, // 禁止表名复数化
		},
	})
	if err != nil {
		panic(err)
	}
	db, err := gormBD.DB()
	if err != nil {
		panic(err)
	}

	// 设置最大空闲连接数
	db.SetMaxIdleConns(64)

	// 设置最大打开连接数
	db.SetMaxOpenConns(64)

	// 设置连接可复用的最大时间
	db.SetConnMaxIdleTime(time.Minute)

	// 设置连接存活的最大时间
	db.SetConnMaxLifetime(time.Minute)

	// 创建数据库连接
	sqlConn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:        c,
		UserTestModel: models.NewUserTestModel(gormBD, sqlConn, c.Cache),
	}
}
