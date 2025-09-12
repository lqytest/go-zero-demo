package dmquery

import (
	//"github.com/zeromicro/go-zero/core/stores/sqlx"
	_ "gitee.com/chunanyong/dm"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// DmConfig 达梦数据库配置
type DmConfig struct {
	DataSource string // 达梦数据库连接串
	//MaxOpenConns    int    // 最大打开连接数
	//MaxIdleConns    int    // 最大空闲连接数
	//ConnMaxLifetime int    // 连接最大生存期(秒)
}

// NewDmClient 创建达梦数据库客户端
func NewDmClient(c DmConfig) sqlx.SqlConn {
	// 初始化达梦数据库连接
	db := sqlx.NewSqlConn("dm", c.DataSource) // 注意：达梦驱动兼容mysql的接口，所以使用NewMysql方法

	// 设置连接池参数
	//db.SetMaxOpenConns(c.MaxOpenConns)
	//db.SetMaxIdleConns(c.MaxIdleConns)
	//db.SetConnMaxLifetime(c.ConnMaxLifetime)

	// 返回数据库连接 ---- 注意：返回的类型是sqlx.SqlConn，而不是*sql.DB

	return db
}

// 达梦数据库连接串格式示例:
// "username/password@tcp(host:port)/database?charset=utf8"
