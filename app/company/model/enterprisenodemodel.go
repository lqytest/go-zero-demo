package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ EnterpriseNodeModel = (*customEnterpriseNodeModel)(nil)

type (
	// EnterpriseNodeModel is an interface to be customized, add more methods here,
	// and implement the added methods in customEnterpriseNodeModel.
	EnterpriseNodeModel interface {
		enterpriseNodeModel
	}

	customEnterpriseNodeModel struct {
		*defaultEnterpriseNodeModel
	}
)

// NewEnterpriseNodeModel returns a model for the database table.
func NewEnterpriseNodeModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) EnterpriseNodeModel {
	return &customEnterpriseNodeModel{
		defaultEnterpriseNodeModel: newEnterpriseNodeModel(conn, c, opts...),
	}
}
