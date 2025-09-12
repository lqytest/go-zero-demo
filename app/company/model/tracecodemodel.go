package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ TraceCodeModel = (*customTraceCodeModel)(nil)

type (
	// TraceCodeModel is an interface to be customized, add more methods here,
	// and implement the added methods in customTraceCodeModel.
	TraceCodeModel interface {
		traceCodeModel
	}

	customTraceCodeModel struct {
		*defaultTraceCodeModel
	}
)

// NewTraceCodeModel returns a model for the database table.
func NewTraceCodeModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) TraceCodeModel {
	return &customTraceCodeModel{
		defaultTraceCodeModel: newTraceCodeModel(conn, c, opts...),
	}
}
