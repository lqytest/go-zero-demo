package querybuilder

import (
	"database/sql"
	"fmt"
	"strings"

	_ "gitee.com/chunanyong/dm" // 达梦数据库驱动
)

// QueryBuilder 查询构造器结构体
type QueryBuilder struct {
	db        *sql.DB
	tableName string
	where     []string
	args      []interface{}
	columns   []string
	joins     []string
	orderBy   string
	groupBy   string
	having    string
	limit     string
	offset    string
}

// NewQueryBuilder 创建新的查询构造器实例
func NewQueryBuilder(db *sql.DB) *QueryBuilder {
	return &QueryBuilder{
		db: db,
	}
}

// Table 设置表名
func (qb *QueryBuilder) Table(tableName string) *QueryBuilder {
	qb.tableName = tableName
	return qb
}

// Select 设置查询字段
func (qb *QueryBuilder) Select(columns ...string) *QueryBuilder {
	qb.columns = columns
	return qb
}

// Where 添加 WHERE 条件
func (qb *QueryBuilder) Where(condition string, args ...interface{}) *QueryBuilder {
	qb.where = append(qb.where, condition)
	qb.args = append(qb.args, args...)
	return qb
}

// Join 添加 JOIN 子句
func (qb *QueryBuilder) Join(joinType, table, condition string) *QueryBuilder {
	qb.joins = append(qb.joins, fmt.Sprintf("%s JOIN %s ON %s", joinType, table, condition))
	return qb
}

// OrderBy 设置排序
func (qb *QueryBuilder) OrderBy(field string, direction string) *QueryBuilder {
	if direction == "" {
		direction = "ASC"
	}
	qb.orderBy = fmt.Sprintf("ORDER BY %s %s", field, direction)
	return qb
}

// GroupBy 设置分组
func (qb *QueryBuilder) GroupBy(fields string) *QueryBuilder {
	qb.groupBy = fmt.Sprintf("GROUP BY %s", fields)
	return qb
}

// Having 设置 HAVING 条件
func (qb *QueryBuilder) Having(condition string, args ...interface{}) *QueryBuilder {
	qb.having = condition
	qb.args = append(qb.args, args...)
	return qb
}

// Limit 设置限制条数
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.limit = fmt.Sprintf("LIMIT %d", limit)
	return qb
}

// Offset 设置偏移量
func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.offset = fmt.Sprintf("OFFSET %d", offset)
	return qb
}

// Get 执行查询并返回多条记录
func (qb *QueryBuilder) Get() (*sql.Rows, error) {
	query, args := qb.buildSelectQuery()
	return qb.db.Query(query, args...)
}

// First 执行查询并返回单条记录
func (qb *QueryBuilder) First() (*sql.Row, error) {
	query, args := qb.buildSelectQuery()
	//query += " LIMIT 1"
	fmt.Println("sql:", query)
	return qb.db.QueryRow(query, args...), nil
}

// buildSelectQuery 构建 SELECT 查询语句
func (qb *QueryBuilder) buildSelectQuery() (string, []interface{}) {
	columns := "*"
	if len(qb.columns) > 0 {
		columns = strings.Join(qb.columns, ", ")
	}

	query := fmt.Sprintf("SELECT %s FROM %s", columns, qb.tableName)

	if len(qb.joins) > 0 {
		query += " " + strings.Join(qb.joins, " ")
	}

	if len(qb.where) > 0 {
		fmt.Println("where:", qb.where)
		query += " WHERE " + strings.Join(qb.where, " AND ")
	}

	if qb.groupBy != "" {
		query += " " + qb.groupBy
	}

	if qb.having != "" {
		query += " HAVING " + qb.having
	}

	if qb.orderBy != "" {
		query += " " + qb.orderBy
	}

	if qb.limit != "" {
		query += " " + qb.limit
	}

	if qb.offset != "" {
		query += " " + qb.offset
	}

	return query, qb.args
}

// Insert 插入数据
func (qb *QueryBuilder) Insert(data map[string]interface{}) (sql.Result, error) {
	columns := []string{}
	placeholders := []string{}
	args := []interface{}{}

	for col, val := range data {
		columns = append(columns, col)
		placeholders = append(placeholders, "?")
		args = append(args, val)
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		qb.tableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	return qb.db.Exec(query, args...)
}

// BatchInsert 批量插入数据
func (qb *QueryBuilder) BatchInsert(data []map[string]interface{}) (sql.Result, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("no data to insert")
	}

	// 获取所有列名
	columns := []string{}
	for col := range data[0] {
		columns = append(columns, col)
	}

	// 构建值部分
	valueStrings := []string{}
	valueArgs := []interface{}{}

	for _, row := range data {
		placeholders := []string{}
		for _, col := range columns {
			placeholders = append(placeholders, "?")
			valueArgs = append(valueArgs, row[col])
		}
		valueStrings = append(valueStrings, "("+strings.Join(placeholders, ", ")+")")
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES %s",
		qb.tableName,
		strings.Join(columns, ", "),
		strings.Join(valueStrings, ", "),
	)

	return qb.db.Exec(query, valueArgs...)
}

// Update 更新数据
func (qb *QueryBuilder) Update(data map[string]interface{}) (sql.Result, error) {
	columns := []string{}
	args := []interface{}{}

	for col, val := range data {
		columns = append(columns, fmt.Sprintf("%s = ?", col))
		args = append(args, val)
	}

	// 添加 WHERE 条件的参数
	args = append(args, qb.args...)

	query := fmt.Sprintf(
		"UPDATE %s SET %s",
		qb.tableName,
		strings.Join(columns, ", "),
	)

	if len(qb.where) > 0 {
		query += " WHERE " + strings.Join(qb.where, " AND ")
	}

	return qb.db.Exec(query, args...)
}

// Delete 删除数据
func (qb *QueryBuilder) Delete() (sql.Result, error) {
	query := fmt.Sprintf("DELETE FROM %s", qb.tableName)

	if len(qb.where) > 0 {
		query += " WHERE " + strings.Join(qb.where, " AND ")
	}

	return qb.db.Exec(query, qb.args...)
}

// Paginate 分页查询
func (qb *QueryBuilder) Paginate(page, perPage int) (*sql.Rows, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	offset := (page - 1) * perPage
	qb.Limit(perPage).Offset(offset)

	return qb.Get()
}

// Count 统计数量
func (qb *QueryBuilder) Count() (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", qb.tableName)

	if len(qb.joins) > 0 {
		query += " " + strings.Join(qb.joins, " ")
	}

	if len(qb.where) > 0 {
		query += " WHERE " + strings.Join(qb.where, " AND ")
	}

	var count int
	err := qb.db.QueryRow(query, qb.args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// Transaction 执行事务
func (qb *QueryBuilder) Transaction(fn func(*sql.Tx) error) error {
	tx, err := qb.db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			err := tx.Rollback()
			if err != nil {
				return
			}
			panic(p)
		} else if err != nil {
			err := tx.Rollback()
			if err != nil {
				return
			}
		} else {
			err = tx.Commit()
		}
	}()

	err = fn(tx)
	return err
}
