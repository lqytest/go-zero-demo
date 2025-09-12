package main

import (
	"database/sql"
	"fmt"
	_ "gitee.com/chunanyong/dm" // 达梦数据库驱动
	_ "github.com/go-sql-driver/mysql"
	"log"
	"shangmatong/common/querybuilder"
	"testing"
)

// DmConfig 达梦数据库配置
type DmConfig struct {
	DataSource string // 连接字符串
	//MaxOpenConns    int    // 最大打开连接数
	//MaxIdleConns    int    // 最大空闲连接数
	//ConnMaxLifetime int    // 连接最大存活时间(秒)
}

// User 示例用户结构体
type User struct {
	Id       int64  `db:"id"`
	Username string `db:"username"`
	Password string `db:"password"`
}

type SyUser struct {
	Id       int64  `db:"id"`
	Username string `db:"username"`
	Password string `db:"password"`
}

func main() {

	// 连接达梦数据库:cite[1]:cite[6]
	// 格式: dm://用户名:密码@主机:端口?模式=模式名
	db, err := sql.Open("dm", "dm://SYSDBA:FFDdfdf4567841@127.0.0.1:10007?schema=SYSDBA")
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err.Error())
		log.Fatal("数据库连接失败:", err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			fmt.Printf("数据库关闭失败: %v\n", err.Error())
		}
	}(db)
	fmt.Printf("数据库连接成功: %v\n", db)

	err = db.Ping()
	if err != nil {
		log.Fatal("数据库连接验证失败:", err)
	}
	// 创建查询构造器实例
	qb := querybuilder.NewQueryBuilder(db)

	// 分页查询
	page := 2
	perPage := 10
	_, err = qb.Table(`"sy_user"`).
		Select(`"id"`, `"username"`, `"password"`).
		OrderBy(`"id"`, "ASC").
		Paginate(page, perPage)
	if err != nil {
		log.Fatal("分页查询失败:", err)
	}

	num := testing.B{
		N: 999,
	}

	fmt.Printf("testing查询结果: ", num.N)

	//defer rows.Close()

	// 查询一条数据
	/*	res, err := qb.Table(`"sy_user"`).Select(`"id"`, `"username"`, `"password"`).Where(`"id" = ?`, 18).First()
		if err != nil {
			log.Fatal("查询一条数据失败2:", err)
		}
		var user SyUser
		err = res.Scan(&user.Id, &user.Username, &user.Password)
		if err != nil {
			log.Fatal("查询一条数据失败3333:", err)
		}
		fmt.Printf("查询一条数据结果: %+v\n", user)*/

	//
	//// 9. 统计数量
	//count, err := qb.Table(`"sakx_pay_admin"`).
	//	Count()
	//if err != nil {
	//	log.Fatal("统计失败:", err)
	//}
	//fmt.Printf("年龄大于25岁的用户有 %d 个\n", count)
	//
	//// 《插入数据》
	//// 创建查询构造器实例
	////qb2 := querybuilder.NewQueryBuilder(db)
	//
	//// 1. 插入数据
	///*	result, err := qb2.Table(`"sy_user"`).Insert(map[string]interface{}{
	//		`"username"`: "admin222",
	//		`"password"`: "zhangsan@example.com",
	//	})
	//	if err != nil {
	//		log.Fatal("插入失败:", err)
	//	}
	//	lastInsertID, _ := result.LastInsertId()
	//	fmt.Printf("插入成功，ID: %d\n", lastInsertID)*/
	//
	//// 2. 批量插入数据
	//data := []map[string]interface{}{
	//	{
	//		`"username"`: "admin1111",
	//		`"password"`: "zhangsan@example.com",
	//	},
	//	{
	//		`"username"`: "admin2222",
	//		`"password"`: "lisi@example.com",
	//	},
	//}
	//_, err = qb.Table(`"sy_user"`).BatchInsert(data)
	//if err != nil {
	//	log.Fatal("批量插入失败:", err)
	//}
	//fmt.Printf("批量插入成功，ID")
	//
	////  事务处理
	//err = qb.Transaction(func(tx *sql.Tx) error {
	//	// 在事务中执行多个操作
	//	_, err := tx.Exec(`UPDATE "sy_user" SET "type" = "type" + ? WHERE "id" = ?`, 5, 1)
	//	if err != nil {
	//		return err
	//	}
	//
	//	_, err = tx.Exec(`UPDATE "sy_user" SET "status" =  ? WHERE "id" = ?`, 2, 1)
	//	if err != nil {
	//		return err
	//	}
	//
	//	return nil
	//})
	//if err != nil {
	//	log.Fatal("事务执行失败:", err)
	//}
	//fmt.Printf("事务执行成功")
	//
	//// 更新操作
	//_, err = qb.Table(`"sy_user"`).
	//	Where(`"id" = ?`, 1).
	//	Update(map[string]interface{}{
	//		`"username"`: "李四",
	//		`"password"`: "fdsafdsa",
	//	})
	//if err != nil {
	//	log.Fatal("更新失败:", err)
	//}
	//fmt.Printf("更新了")
	//
	//// 删除操作
	//_, err = qb.Table(`"sy_user"`).
	//	Where(`"id" = ?`, 1).
	//	Delete()
	//if err != nil {
	//	log.Fatal("删除失败:", err)
	//}
	//fmt.Printf("删除了")
	//
	//// 6. 分页查询:cite[10]
	//page := 2
	//perPage := 10
	//_, err = qb.Table(`"sy_user"`).
	//	Select(`"id"`, `"username"`, `"password"`).
	//	OrderBy(`"id"`, "ASC").
	//	Paginate(page, perPage)
	//if err != nil {
	//	log.Fatal("分页查询失败:", err)
	//}
	//fmt.Printf("分页查询结果: ")
	//
	//// 7.多表查询
	///*	_, err = qb.Table("users").
	//		Select("users.name", "orders.amount", "orders.order_date").
	//		Join("INNER", "orders", "users.id = orders.user_id").
	//		Where("orders.amount > ?", 100).
	//		Get()
	//	if err != nil {
	//		log.Fatal("多表查询失败:", err)
	//	}*/
	//
	//// 查询一条数据
	//res, err := qb.Table(`"sy_user"`).Select(`"id"`, `"username"`, `"password"`).Where(`"id" = ?`, 2).First()
	//if err != nil {
	//	log.Fatal("查询一条数据失败2:", err)
	//}
	//var user SyUser
	//err = res.Scan(&user.Id, &user.Username, &user.Password)
	//if err != nil {
	//	log.Fatal("查询一条数据失败3333:", err)
	//}
	//fmt.Printf("查询一条数据结果: %+v\n", user)
	// 初始化达梦数据库配置
	/*	config := dmquery.DmConfig{
		DataSource: "dm://SYSDBA:FFDdfdf4567841@127.0.0.1:10007?schema=SYSDBA",
		//DataSource: "SYSDBA:FFDdfdf4567841@tcp(127.0.0.1:10007)/SYSDBA",
		//DataSource: "root:root@tcp(127.0.0.1:3306)/shangmatong?charset=utf8mb4&parseTime=True&loc=Local",
		//MaxOpenConns:    20,
		//MaxIdleConns:    10,
		//ConnMaxLifetime: 300,
	}*/
	// 创建数据库连接
	/*	db := dmquery.NewDmClient(config)
		//defer db.Close()
		// 创建查询构造器
		builder := dmquery.NewQueryBuilder(db, `"sakx_pay_admin"`)
		//fmt.Printf("查询3: %v\n", db)
		// 示例1: 查询单条记录
		var user User
		err := builder.Select(`"id"`, `"username"`, `"password"`).
			//Where("status = ?", 1).
			//And("age > ?", 18).
			OrderBy(`"id"`, true).
			Find(context.Background(), &user)
		//fmt.Printf("查询4-1", err.Error())
		if err != nil {
			fmt.Printf("查询失败: %v\n", err)
		} else {
			fmt.Printf("查询结果: %+v\n", user)
		}*/
	//fmt.Printf("查询4")

	// 示例2: 查询多条记录
	/*	builder = dmquery.NewQueryBuilder(db, "users") // 重置构造器
		var users []User
		err = builder.Select("id", "name", "email").
			Where("status = ?", 1).
			OrderBy("created_at", true).
			Limit(10).
			Offset(0).
			FindAll(context.Background(), &users)
		if err != nil {
			fmt.Printf("查询多条失败: %v\n", err)
		} else {
			fmt.Printf("查询多条结果: %+v\n", users)
		}*/

	// 示例3: 插入记录
	/*	newUser := &User{
			Username: "admin878",
			Password: "fdasfdsafdsafd",
		}
		fmt.Printf("插入前: %+v\n", newUser)
		builder = dmquery.NewQueryBuilder(db, `"sakx_pay_admin"`)
		insertId, err := builder.Insert(context.Background(), &newUser)
		if err != nil {
			fmt.Printf("插入失败: %v\n", err)
		} else {
			fmt.Printf("插入成功，ID: %d\n", insertId)
		}*/

	// 示例4: 更新记录
	/*	builder = dmquery.NewQueryBuilder(db, `"sakx_pay_admin"`)
		affected, err := builder.Where(`"id = ?"`, insertId).
			Update(context.Background(), User{Username: "admin1111"})
		if err != nil {
			fmt.Printf("更新失败: %v\n", err)
		} else {
			fmt.Printf("更新成功，影响行数: %d\n", affected)
		}
	*/
	// 示例5: 统计记录数
	/*	builder = dmquery.NewQueryBuilder(db, "users")
		count, err := builder.Where("status = ?", 1).Count(context.Background())
		if err != nil {
			fmt.Printf("统计失败: %v\n", err)
		} else {
			fmt.Printf("有效用户数: %d\n", count)
		}*/

	// 示例6: 删除记录
	/*	builder = dmquery.NewQueryBuilder(db, "users")
		affected, err = builder.Where("id = ?", insertId).Delete(context.Background())
		if err != nil {
			fmt.Printf("删除失败: %v\n", err)
		} else {
			fmt.Printf("删除成功，影响行数: %d\n", affected)
		}*/
}

// SQLX性能基准测试
/*func BenchmarkSQLXFindOne(b *testing.B) {
	model := newUserModel()
	for i := 0; i < b.N; i++ {
		_, _ = model.FindOne(int64(i % 1000))
	}
}

// GORM性能基准测试
func BenchmarkGORMFindOne(b *testing.B) {
	db := initGORM()
	for i := 0; i < b.N; i++ {
		var user User
		_ = db.First(&user, i%1000).Error
	}
}*/
