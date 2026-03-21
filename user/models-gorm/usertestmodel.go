package models_gorm

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/gorm"
)

var _ UserTestModel = (*customUserTestModel)(nil)

type (
	// UserTestModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserTestModel.
	UserTestModel interface {
		userTestModel
	}

	customUserTestModel struct {
		*defaultUserTestModel
	}
)

// NewUserTestModel returns a model for the database table.
func NewUserTestModel(conn *gorm.DB, connS sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserTestModel {
	return &customUserTestModel{
		defaultUserTestModel: newUserTestModel(conn, connS, c, opts...),
	}
}
