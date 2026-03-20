package svc

import (
	"github.com/ronincoder666/goim/user/models"
	"github.com/ronincoder666/goim/user/rpc/internal/config"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config

	// 用户数据模型
	UserTestModel models.UserTestModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 创建数据库连接
	sqlConn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config:        c,
		UserTestModel: models.NewUserTestModel(sqlConn, c.Cache),
	}
}
