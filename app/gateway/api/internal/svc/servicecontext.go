package svc

import (
	_ "gitee.com/chunanyong/dm"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"shangmatong/app/gateway/api/internal/config"
)

type ServiceContext struct {
	Config config.Config
	DmDb   sqlx.SqlConn
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := sqlx.NewSqlConn("dm", c.Dm.DataSource)
	return &ServiceContext{
		Config: c,
		DmDb:   db,
	}
}
