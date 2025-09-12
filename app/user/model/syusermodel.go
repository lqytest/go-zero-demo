package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ SyUserModel = (*customSyUserModel)(nil)

type (
	// SyUserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSyUserModel.
	SyUserModel interface {
		syUserModel
	}

	customSyUserModel struct {
		*defaultSyUserModel
	}
)

// NewSyUserModel returns a model for the database table.
func NewSyUserModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) SyUserModel {
	return &customSyUserModel{
		defaultSyUserModel: newSyUserModel(conn, c, opts...),
	}
}
