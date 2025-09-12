package dao

import (
	"context"
	"database/sql"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// QueryBuilder 基于squirrel的查询构造器
type QueryBuilder struct {
	builder     squirrel.StatementBuilderType // squirrel核心构造器
	conn        sql.Conn                      // go-zero的DB/Tx连接（统一接口）
	placeholder squirrel.PlaceholderFormat    // 数据库占位符格式（适配MySQL/PostgreSQL等）
}

// NewQueryBuilder 从sqlx.DB创建查询构造器（普通查询场景）
func NewQueryBuilder(conn *sql.DB) *QueryBuilder {
	return &QueryBuilder{
		builder:     squirrel.NewStatementBuilder(),
		conn:        conn,
		placeholder: squirrel.Question, // 默认MySQL占位符（?）
	}
}

// NewTxQueryBuilder 从sqlx.Tx创建查询构造器（事务场景）
func NewTxQueryBuilder(tx *sqlx.Tx) *QueryBuilder {
	return &QueryBuilder{
		builder:     squirrel.NewStatementBuilder(),
		conn:        tx,
		placeholder: squirrel.Question,
	}
}

// SetPlaceholderFormat 设置数据库占位符格式（如PostgreSQL用$squirrel.Dollar）
func (qb *QueryBuilder) SetPlaceholderFormat(format squirrel.PlaceholderFormat) *QueryBuilder {
	qb.placeholder = format
	return qb
}

// Select 构建SELECT语句（支持多列）
func (qb *QueryBuilder) Select(cols ...string) *QueryBuilder {
	qb.builder = qb.builder.Select(cols...)
	return qb
}

// From 构建FROM语句（表名）
func (qb *QueryBuilder) From(table string) *QueryBuilder {
	qb.builder = qb.builder.From(table)
	return qb
}

// Join 构建JOIN语句（支持INNER/LEFT/RIGHT JOIN）
func (qb *QueryBuilder) Join(joinClause string, args ...interface{}) *QueryBuilder {
	qb.builder = qb.builder.Join(joinClause, args...)
	return qb
}

// Where 构建WHERE条件（支持多种条件格式，如map/表达式）
// 示例：qb.Where("age > ?", 18) 或 qb.Where(squirrel.Eq{"status": 1})
func (qb *QueryBuilder) Where(cond interface{}, args ...interface{}) *QueryBuilder {
	qb.builder = qb.builder.Where(cond, args...)
	return qb
}

// And 追加AND条件
func (qb *QueryBuilder) And(cond interface{}, args ...interface{}) *QueryBuilder {
	qb.builder = qb.builder.And(cond, args...)
	return qb
}

// Or 追加OR条件
func (qb *QueryBuilder) Or(cond interface{}, args ...interface{}) *QueryBuilder {
	qb.builder = qb.builder.Or(cond, args...)
	return qb
}

// GroupBy 构建GROUP BY语句
func (qb *QueryBuilder) GroupBy(cols ...string) *QueryBuilder {
	qb.builder = qb.builder.GroupBy(cols...)
	return qb
}

// Having 构建HAVING条件
func (qb *QueryBuilder) Having(cond interface{}, args ...interface{}) *QueryBuilder {
	qb.builder = qb.builder.Having(cond, args...)
	return qb
}

// OrderBy 构建ORDER BY语句（示例："id DESC"）
func (qb *QueryBuilder) OrderBy(clause string) *QueryBuilder {
	qb.builder = qb.builder.OrderBy(clause)
	return qb
}

// Insert 构建INSERT语句（表名+列名）
func (qb *QueryBuilder) Insert(table string, cols ...string) *QueryBuilder {
	qb.builder = squirrel.Insert(table).Columns(cols...)
	return qb
}

// Values 为INSERT语句添加值（支持单条/多条）
// 示例：qb.Values(1, "张三") 或 qb.Values(2, "李四").Values(3, "王五")
func (qb *QueryBuilder) Values(values ...interface{}) *QueryBuilder {
	if insertBuilder, ok := qb.builder.(*squirrel.InsertBuilder); ok {
		qb.builder = insertBuilder.Values(values...)
	}
	return qb
}

// Update 构建UPDATE语句（表名）
func (qb *QueryBuilder) Update(table string) *QueryBuilder {
	qb.builder = squirrel.Update(table)
	return qb
}

// Set 为UPDATE语句设置字段值（支持map/键值对）
// 示例：qb.Set("name", "张三") 或 qb.Set(squirrel.Eq{"age": 20})
func (qb *QueryBuilder) Set(col string, val interface{}) *QueryBuilder {
	if updateBuilder, ok := qb.builder.(*squirrel.UpdateBuilder); ok {
		qb.builder = updateBuilder.Set(col, val)
	}
	return qb
}

// SetMap 批量设置UPDATE字段（map格式，key=列名，value=值）
func (qb *QueryBuilder) SetMap(data map[string]interface{}) *QueryBuilder {
	if updateBuilder, ok := qb.builder.(*squirrel.UpdateBuilder); ok {
		qb.builder = updateBuilder.SetMap(data)
	}
	return qb
}

// Delete 构建DELETE语句（表名）
func (qb *QueryBuilder) Delete(table string) *QueryBuilder {
	qb.builder = squirrel.Delete(table)
	return qb
}

// Paginate 执行分页查询（自动计算总条数+总页数）
// page：当前页码（从1开始），pageSize：每页条数，dest：接收数据的切片指针
func (qb *QueryBuilder) Paginate(ctx context.Context, page, pageSize int, dest interface{}) (*PageResult, error) {
	// 1. 参数校验与默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 { // 限制最大页大小，避免性能问题
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 2. 克隆构造器查询总条数（避免修改原构造器的Limit/Offset）
	countQB := qb.clone().Select("COUNT(*)")
	// 移除原构造器的Limit和Offset（防止影响计数）
	if selBuilder, ok := countQB.builder.(*squirrel.SelectBuilder); ok {
		selBuilder.Limit(0).Offset(0)
		countQB.builder = selBuilder
	}

	// 3. 执行总条数查询
	var total int64
	if err := countQB.Get(ctx, &total); err != nil {
		return nil, err
	}

	// 4. 执行分页数据查询
	qb.builder = qb.builder.Limit(uint64(pageSize)).Offset(uint64(offset))
	if err := qb.SelectList(ctx, dest); err != nil {
		return nil, err
	}

	// 5. 组装分页结果
	return &PageResult{
		List:      dest,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: calcTotalPage(total, pageSize),
	}, nil
}

// Get 执行单条数据查询（dest：接收数据的结构体指针）
func (qb *QueryBuilder) Get(ctx context.Context, dest interface{}) error {
	sqlStr, args, err := qb.buildSQL()
	if err != nil {
		return err
	}
	return qb.conn.GetCtx(ctx, dest, sqlStr, args...)
}

// SelectList 执行多条数据查询（dest：接收数据的切片指针）
func (qb *QueryBuilder) SelectList(ctx context.Context, dest interface{}) error {
	sqlStr, args, err := qb.buildSQL()
	if err != nil {
		return err
	}
	return qb.conn.SelectCtx(ctx, dest, sqlStr, args...)
}

// Exec 执行写操作（INSERT/UPDATE/DELETE）
func (qb *QueryBuilder) Exec(ctx context.Context) (sql.Result, error) {
	sqlStr, args, err := qb.buildSQL()
	if err != nil {
		return nil, err
	}
	return qb.conn.ExecCtx(ctx, sqlStr, args...)
}

// buildSQL 生成最终SQL和参数（自动适配占位符）
func (qb *QueryBuilder) buildSQL() (string, []interface{}, error) {
	return qb.builder.PlaceholderFormat(qb.placeholder).ToSql()
}

// clone 克隆查询构造器（避免多场景复用导致的状态污染）
func (qb *QueryBuilder) clone() *QueryBuilder {
	return &QueryBuilder{
		builder:     qb.builder,
		conn:        qb.conn,
		placeholder: qb.placeholder,
	}
}
