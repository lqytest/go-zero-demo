package userll

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserLlModel = (*customUserLlModel)(nil)

type (
	// UserLlModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserLlModel.
	UserLlModel interface {
		userLlModel
	}

	customUserLlModel struct {
		*defaultUserLlModel
	}
)

// NewUserLlModel returns a model for the database table.
func NewUserLlModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserLlModel {
	return &customUserLlModel{
		defaultUserLlModel: newUserLlModel(conn, c, opts...),
	}
}
