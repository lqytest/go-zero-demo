package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CodeAuditModel = (*customCodeAuditModel)(nil)

type (
	// CodeAuditModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCodeAuditModel.
	CodeAuditModel interface {
		codeAuditModel
	}

	customCodeAuditModel struct {
		*defaultCodeAuditModel
	}
)

// NewCodeAuditModel returns a model for the database table.
func NewCodeAuditModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CodeAuditModel {
	return &customCodeAuditModel{
		defaultCodeAuditModel: newCodeAuditModel(conn, c, opts...),
	}
}
