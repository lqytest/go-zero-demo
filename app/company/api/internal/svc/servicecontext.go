package svc

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"shangmatong/app/company/api/internal/config"
	"shangmatong/app/company/model/user"
)

type ServiceContext struct {
	Config config.Config
	//Redis       *redis.Redis
	UserModel user.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	//newRedis := redis.New(c.Redis.Address, redisConfig(c))
	//db := sqlx.NewSqlConn("mysql", c.Mysql.DataSource)
	conn := sqlx.NewMysql(c.DataSource)
	//redisConn := redis.MustNewRedis(c.Redis)
	return &ServiceContext{
		Config:    c,
		UserModel: user.NewUserModel(conn),
	}
}
