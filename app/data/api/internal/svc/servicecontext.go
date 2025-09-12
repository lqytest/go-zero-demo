package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"shangmatong/app/data/api/internal/config"
	"shangmatong/app/data/model"
)

type ServiceContext struct {
	Config        config.Config
	TestUserModel model.TestUserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewSqlConn("mysql", c.DB.DataSource)
	return &ServiceContext{
		Config:        c,
		TestUserModel: model.NewTestUserModel(conn),
	}
}
