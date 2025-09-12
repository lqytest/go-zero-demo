package base

import (
	"fmt"
	"strings"
)

// DmQueryBuilder 达梦数据库查询构建器接口
type DmQueryBuilder interface {
	Select(fields ...string) DmQueryBuilder
	Where(condition string, args ...interface{}) DmQueryBuilder
	AndWhere(condition string, args ...interface{}) DmQueryBuilder
	OrWhere(condition string, args ...interface{}) DmQueryBuilder
	OrderBy(order string) DmQueryBuilder
	GroupBy(group string) DmQueryBuilder
	Having(having string) DmQueryBuilder
	Limit(limit int) DmQueryBuilder
	Offset(offset int) DmQueryBuilder
	Join(join string) DmQueryBuilder
	LeftJoin(join string) DmQueryBuilder
	RightJoin(join string) DmQueryBuilder
	Build() (string, []interface{})
}

type dmQueryBuilder struct {
	table      string
	fields     []string
	whereExprs []string
	whereArgs  []interface{}
	orderBy    string
	groupBy    string
	having     string
	limit      int
	offset     int
	joins      []string
}

// NewDmQueryBuilder 创建新的达梦查询构建器
func NewDmQueryBuilder(table string) DmQueryBuilder {
	return &dmQueryBuilder{
		table: table,
	}
}

func (q *dmQueryBuilder) Select(fields ...string) DmQueryBuilder {
	q.fields = fields
	return q
}

func (q *dmQueryBuilder) Where(condition string, args ...interface{}) DmQueryBuilder {
	q.whereExprs = append(q.whereExprs, condition)
	q.whereArgs = append(q.whereArgs, args...)
	return q
}

func (q *dmQueryBuilder) AndWhere(condition string, args ...interface{}) DmQueryBuilder {
	if len(q.whereExprs) > 0 {
		condition = "AND " + condition
	}
	return q.Where(condition, args...)
}

func (q *dmQueryBuilder) OrWhere(condition string, args ...interface{}) DmQueryBuilder {
	if len(q.whereExprs) > 0 {
		condition = "OR " + condition
	}
	return q.Where(condition, args...)
}

func (q *dmQueryBuilder) OrderBy(order string) DmQueryBuilder {
	q.orderBy = order
	return q
}

func (q *dmQueryBuilder) GroupBy(group string) DmQueryBuilder {
	q.groupBy = group
	return q
}

func (q *dmQueryBuilder) Having(having string) DmQueryBuilder {
	q.having = having
	return q
}

func (q *dmQueryBuilder) Limit(limit int) DmQueryBuilder {
	q.limit = limit
	return q
}

func (q *dmQueryBuilder) Offset(offset int) DmQueryBuilder {
	q.offset = offset
	return q
}

func (q *dmQueryBuilder) Join(join string) DmQueryBuilder {
	q.joins = append(q.joins, "JOIN "+join)
	return q
}

func (q *dmQueryBuilder) LeftJoin(join string) DmQueryBuilder {
	q.joins = append(q.joins, "LEFT JOIN "+join)
	return q
}

func (q *dmQueryBuilder) RightJoin(join string) DmQueryBuilder {
	q.joins = append(q.joins, "RIGHT JOIN "+join)
	return q
}

func (q *dmQueryBuilder) Build() (string, []interface{}) {
	var sql strings.Builder

	// SELECT部分
	if len(q.fields) == 0 {
		sql.WriteString("SELECT *")
	} else {
		sql.WriteString("SELECT " + strings.Join(q.fields, ", "))
	}

	// FROM部分
	sql.WriteString(" FROM " + q.table)

	// JOIN部分
	if len(q.joins) > 0 {
		sql.WriteString(" " + strings.Join(q.joins, " "))
	}

	// WHERE部分
	if len(q.whereExprs) > 0 {
		sql.WriteString(" WHERE " + strings.Join(q.whereExprs, " "))
	}

	// GROUP BY部分
	if q.groupBy != "" {
		sql.WriteString(" GROUP BY " + q.groupBy)
	}

	// HAVING部分
	if q.having != "" {
		sql.WriteString(" HAVING " + q.having)
	}

	// ORDER BY部分
	if q.orderBy != "" {
		sql.WriteString(" ORDER BY " + q.orderBy)
	}

	// 达梦数据库分页语法
	if q.limit > 0 {
		sql.WriteString(fmt.Sprintf(" LIMIT %d", q.limit))
		if q.offset > 0 {
			sql.WriteString(fmt.Sprintf(" OFFSET %d", q.offset))
		}
	}

	return sql.String(), q.whereArgs
}

// 在dmQueryBuilder结构体方法中添加
func (q *dmQueryBuilder) buildWhere() (string, []interface{}) {
	if len(q.whereExprs) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(q.whereExprs, " "), q.whereArgs
}
