package dmquery

import (
	"context"
	"fmt"
	_ "gitee.com/chunanyong/dm"
	"regexp"

	//_ "github.com/dameng/DmGoDriver" // 达梦数据库驱动
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"reflect"
	"strings"
)

// QueryBuilder 达梦数据库查询构造器
type QueryBuilder struct {
	db          sqlx.SqlConn
	table       string
	fields      []string
	where       []string
	args        []interface{}
	orderBy     []string
	groupBy     []string
	having      []string
	limit       int
	offset      int
	isForUpdate bool
}

// NewQueryBuilder 创建新的查询构造器
func NewQueryBuilder(db sqlx.SqlConn, table string) *QueryBuilder {
	return &QueryBuilder{
		db:     db,
		table:  table,
		fields: []string{"*"},
	}
}

// Select 指定查询字段
func (qb *QueryBuilder) Select(fields ...string) *QueryBuilder {
	qb.fields = fields
	return qb
}

// Where 添加WHERE条件
func (qb *QueryBuilder) Where(condition string, args ...interface{}) *QueryBuilder {
	qb.where = append(qb.where, condition)
	qb.args = append(qb.args, args...)
	return qb
}

// And 链式添加AND条件
func (qb *QueryBuilder) And(condition string, args ...interface{}) *QueryBuilder {
	if len(qb.where) > 0 {
		qb.where = append(qb.where, "AND "+condition)
	} else {
		qb.where = append(qb.where, condition)
	}
	qb.args = append(qb.args, args...)
	return qb
}

// Or 链式添加OR条件
func (qb *QueryBuilder) Or(condition string, args ...interface{}) *QueryBuilder {
	if len(qb.where) > 0 {
		qb.where = append(qb.where, "OR "+condition)
	} else {
		qb.where = append(qb.where, condition)
	}
	qb.args = append(qb.args, args...)
	return qb
}

// OrderBy 添加排序条件
func (qb *QueryBuilder) OrderBy(field string, desc ...bool) *QueryBuilder {
	order := field
	if len(desc) > 0 && desc[0] {
		order += " DESC"
	} else {
		order += " ASC"
	}
	qb.orderBy = append(qb.orderBy, order)
	return qb
}

// GroupBy 添加分组条件
func (qb *QueryBuilder) GroupBy(fields ...string) *QueryBuilder {
	qb.groupBy = fields
	return qb
}

// Having 添加分组筛选条件
func (qb *QueryBuilder) Having(condition string, args ...interface{}) *QueryBuilder {
	qb.having = append(qb.having, condition)
	qb.args = append(qb.args, args...)
	return qb
}

// Limit 添加限制条数
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.limit = limit
	return qb
}

// Offset 添加偏移量
func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.offset = offset
	return qb
}

// ForUpdate 添加FOR UPDATE锁
func (qb *QueryBuilder) ForUpdate() *QueryBuilder {
	qb.isForUpdate = true
	return qb
}

// BuildSelect 构建查询SQL
func (qb *QueryBuilder) BuildSelect() (string, []interface{}) {
	sql := fmt.Sprintf("SELECT %s FROM %s", strings.Join(qb.fields, ", "), qb.table)

	if len(qb.where) > 0 {
		sql += " WHERE " + strings.Join(qb.where, " ")
	}

	if len(qb.groupBy) > 0 {
		sql += " GROUP BY " + strings.Join(qb.groupBy, ", ")
	}

	if len(qb.having) > 0 {
		sql += " HAVING " + strings.Join(qb.having, " ")
	}

	if len(qb.orderBy) > 0 {
		sql += " ORDER BY " + strings.Join(qb.orderBy, ", ")
	}

	// 达梦数据库分页处理
	/*	if qb.limit > 0 || qb.offset > 0 {
		if qb.offset > 0 {
			sql = fmt.Sprintf("SELECT * FROM (SELECT TMP.*, ROWNUM RN FROM (%s) TMP WHERE ROWNUM <= %d) WHERE RN > %d",
				sql, qb.offset+qb.limit, qb.offset)
		} else {
			sql += fmt.Sprintf(" WHERE ROWNUM <= %d", qb.limit)
		}
	}*/

	if qb.isForUpdate {
		sql += " FOR UPDATE"
	}
	return sql, qb.args
}

// Find 查询单条记录
func (qb *QueryBuilder) Find(ctx context.Context, result interface{}) error {
	qb.Limit(1)
	sql, args := qb.BuildSelect()
	return qb.db.QueryRowCtx(ctx, result, sql, args...)
}

// FindAll 查询多条记录
func (qb *QueryBuilder) FindAll(ctx context.Context, result interface{}) error {
	sql, args := qb.BuildSelect()
	return qb.db.QueryRowsCtx(ctx, result, sql, args...)
}

// Insert 插入记录
func (qb *QueryBuilder) Insert(ctx context.Context, data interface{}) (int64, error) {
	values := reflect.ValueOf(data)
	if values.Kind() == reflect.Ptr {
		values = values.Elem()
	}

	var fields []string
	var placeholders []string
	var args []interface{}

	for i := 0; i < values.NumField(); i++ {
		field := values.Type().Field(i)
		tag := field.Tag.Get("db")
		if tag == "" || tag == "-" {
			continue
		}

		//fields = append(fields, tag)
		fields = append(fields, `"`+tag+`"`)
		placeholders = append(placeholders, "?")
		args = append(args, values.Field(i).Interface())
	}

	sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		qb.table,
		strings.Join(fields, ", "),
		strings.Join(placeholders, ", "))

	result, err := qb.db.ExecCtx(ctx, sql, args...)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

// Update 更新记录
func (qb *QueryBuilder) Update(ctx context.Context, data interface{}) (int64, error) {
	values := reflect.ValueOf(data)
	if values.Kind() == reflect.Ptr {
		values = values.Elem()
	}

	var sets []string
	var args []interface{}

	for i := 0; i < values.NumField(); i++ {
		field := values.Type().Field(i)
		tag := field.Tag.Get("db")
		if tag == "" || tag == "-" {
			continue
		}

		sets = append(sets, fmt.Sprintf("%s = ?", tag))
		args = append(args, values.Field(i).Interface())
	}

	// 合并WHERE条件参数
	args = append(args, qb.args...)

	sql := fmt.Sprintf("UPDATE %s SET %s", qb.table, strings.Join(sets, ", "))
	if len(qb.where) > 0 {
		sql += " WHERE " + strings.Join(qb.where, " ")
	}

	result, err := qb.db.ExecCtx(ctx, sql, args...)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// Delete 删除记录
func (qb *QueryBuilder) Delete(ctx context.Context) (int64, error) {
	sql := fmt.Sprintf("DELETE FROM %s", qb.table)
	if len(qb.where) > 0 {
		sql += " WHERE " + strings.Join(qb.where, " ")
	}

	result, err := qb.db.ExecCtx(ctx, sql, qb.args...)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// Count 统计记录数
func (qb *QueryBuilder) Count(ctx context.Context) (int64, error) {
	tempQB := *qb
	tempQB.Select("COUNT(*) AS count")
	tempQB.limit = 0
	tempQB.offset = 0
	tempQB.orderBy = []string{}

	var count int64
	sql, args := tempQB.BuildSelect()
	err := qb.db.QueryRowCtx(ctx, &count, sql, args...)
	return count, err
}

// 转换MySQL反引号为达梦双引号
func ConvertToDM(sql string) string {
	// 替换反引号为双引号
	re := regexp.MustCompile("`([^`]*)`")
	converted := re.ReplaceAllString(sql, `"$1"`)

	// 可选：自动转大写（达梦推荐规范）
	if strings.Contains(converted, "LOWER") {
		converted = strings.ToUpper(converted)
	}
	return converted
}
