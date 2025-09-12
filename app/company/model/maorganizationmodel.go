package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MaOrganizationModel = (*customMaOrganizationModel)(nil)

type (
	// MaOrganizationModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMaOrganizationModel.
	MaOrganizationModel interface {
		maOrganizationModel
	}

	customMaOrganizationModel struct {
		*defaultMaOrganizationModel
	}
)

// NewMaOrganizationModel returns a model for the database table.
func NewMaOrganizationModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MaOrganizationModel {
	return &customMaOrganizationModel{
		defaultMaOrganizationModel: newMaOrganizationModel(conn, c, opts...),
	}
}
