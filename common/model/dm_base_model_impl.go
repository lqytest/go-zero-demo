package base

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type BaseModelImpl[T any] struct {
	conn      sqlx.SqlConn
	tableName string
	pk        string
}

func NewDmBaseModel[T any](conn sqlx.SqlConn, tableName string, pk string) *BaseModelImpl[T] {
	return &BaseModelImpl[T]{
		conn:      conn,
		tableName: tableName,
		pk:        pk,
	}
}

// quoteIdentifier 正确引用达梦标识符
func (m *BaseModelImpl[T]) quoteIdentifier(ident string) string {
	// 达梦需要大写列名和双引号
	// return fmt.Sprintf(`"%s"`, strings.ToUpper(ident))
	return fmt.Sprintf(`"%s"`, ident)
}

// buildFields 构建字段列表
func (m *BaseModelImpl[T]) buildFields(fields []string) string {
	quoted := make([]string, len(fields))
	for i, f := range fields {
		if f == "*" {
			quoted[i] = f
		} else {
			quoted[i] = m.quoteIdentifier(f)
		}

	}
	return strings.Join(quoted, ",")
}

// Transaction 事务处理
func (m *BaseModelImpl[T]) Transaction(fn func(sqlx.Session) error) error {
	return m.conn.Transact(fn)
}

func (m *BaseModelImpl[T]) QueryBuilder(fields ...string) DmQueryBuilder {
	qb := NewDmQueryBuilder(m.tableName)
	if len(fields) == 0 {
		var zero T
		t := reflect.TypeOf(zero)

		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			dbTag := field.Tag.Get("db")
			if dbTag != "" && dbTag != "-" {
				fields = append(fields, m.quoteIdentifier(dbTag))
			}
		}

	}
	qb.Select(fields...)
	return qb
}

// FindByBuilder 使用构建器查询多条记录
func (m *BaseModelImpl[T]) FindByBuilder(qb DmQueryBuilder) ([]*T, error) {
	query, args := qb.Build()
	logx.Infof("Query: %s, Args: %v", query, args)

	var resp []*T
	err := m.conn.QueryRows(&resp, query, args...)
	if err != nil {
		logx.Errorf("FindByBuilder error: %v", err)
		return nil, err
	}
	return resp, nil
}

// FindOneByBuilder 使用构建器查询单条记录
func (m *BaseModelImpl[T]) FindOneByBuilder(qb DmQueryBuilder) (*T, error) {
	query, args := qb.Limit(1).Build()
	logx.Infof("Query: %s, Args: %v", query, args)

	var resp T
	err := m.conn.QueryRow(&resp, query, args...)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		logx.Infof("FindOneByBuilder not found")
		return nil, sqlx.ErrNotFound
	default:
		logx.Errorf("FindOneByBuilder error: %v", err)
		return nil, err
	}
}

// CountByBuilder 使用构建器统计数量
func (m *BaseModelImpl[T]) CountByBuilder(qb DmQueryBuilder) (int64, error) {
	// 复制构建器以避免修改原构建器
	countQb := NewDmQueryBuilder(m.tableName)

	// 保留WHERE条件
	for i, expr := range qb.(*dmQueryBuilder).whereExprs {
		countQb.Where(expr, qb.(*dmQueryBuilder).whereArgs[i])
	}

	// 保留JOIN
	countQb.(*dmQueryBuilder).joins = append(countQb.(*dmQueryBuilder).joins, qb.(*dmQueryBuilder).joins...)

	query, args := countQb.Select("COUNT(*)").Build()
	logx.Infof("Count Query: %s, Args: %v", query, args)

	var count int64
	err := m.conn.QueryRow(&count, query, args...)
	if err != nil {
		logx.Errorf("CountByBuilder error: %v", err)
		return 0, err
	}
	return count, nil
}

// PageListByBuilder 使用构建器分页查询
func (m *BaseModelImpl[T]) PageListByBuilder(qb DmQueryBuilder, page, pageSize uint64) ([]*T, int64, error) {
	// 先获取总数
	total, err := m.CountByBuilder(qb)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []*T{}, 0, nil
	}

	// 再获取分页数据
	offset := (page - 1) * pageSize
	query, args := qb.Limit(int(pageSize)).Offset(int(offset)).Build()
	logx.Infof("Page Query: %s, Args: %v", query, args)

	var resp []*T
	err = m.conn.QueryRows(&resp, query, args...)
	if err != nil {
		logx.Errorf("PageListByBuilder error: %v", err)
		return nil, 0, err
	}
	return resp, total, nil
}

// UpdateByBuilder 使用构建器更新数据
func (m *BaseModelImpl[T]) UpdateByBuilder(qb DmQueryBuilder, data map[string]interface{}) (int64, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("empty data")
	}

	setParts := make([]string, 0, len(data))
	values := make([]interface{}, 0, len(data))

	for field, value := range data {
		setParts = append(setParts, fmt.Sprintf("%s = ?", m.quoteIdentifier(field)))
		values = append(values, value)
	}

	// 获取WHERE条件和参数
	where, whereArgs := qb.(*dmQueryBuilder).buildWhere()
	if where == "" {
		return 0, fmt.Errorf("update without where condition is not allowed")
	}

	values = append(values, whereArgs...)

	query := fmt.Sprintf(`UPDATE %s SET %s %s`,
		m.tableName,
		strings.Join(setParts, ", "),
		where,
	)
	logx.Infof("Update Query: %s, Args: %v", query, values)

	result, err := m.conn.Exec(query, values...)
	if err != nil {
		logx.Errorf("UpdateByBuilder error: %v", err)
		return 0, err
	}

	return result.RowsAffected()
}

// DeleteByBuilder 使用构建器删除数据
func (m *BaseModelImpl[T]) DeleteByBuilder(qb DmQueryBuilder) (int64, error) {
	where, args := qb.(*dmQueryBuilder).buildWhere()
	if where == "" {
		return 0, fmt.Errorf("delete without where condition is not allowed")
	}

	query := fmt.Sprintf(`DELETE FROM %s %s`, m.tableName, where)
	logx.Infof("Delete Query: %s, Args: %v", query, args)

	result, err := m.conn.Exec(query, args...)
	if err != nil {
		logx.Errorf("DeleteByBuilder error: %v", err)
		return 0, err
	}

	return result.RowsAffected()
}

// InsertBuilder 获取插入构建器
func (m *BaseModelImpl[T]) InsertBuilder() DmInsertBuilder {
	return NewInsertBuilder(m.tableName)
}

// InsertByBuilder 使用构建器插入数据
func (m *BaseModelImpl[T]) InsertByBuilder(builder DmInsertBuilder) (int64, error) {
	query, args := builder.Build()
	if query == "" {
		return 0, fmt.Errorf("empty insert query")
	}

	result, err := m.conn.Exec(query, args...)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// BatchInsertByBuilder 使用构建器批量插入数据
func (m *BaseModelImpl[T]) BatchInsertByBuilder(builder DmInsertBuilder) (int64, error) {
	return m.InsertByBuilder(builder)
}

// InsertWithId 插入数据并返回ID
func (m *BaseModelImpl[T]) InsertWithId(builder DmQueryBuilder) (int64, error) {
	// 确保是插入构建器
	insertBuilder, ok := builder.(DmInsertBuilder)
	if !ok {
		return 0, fmt.Errorf("builder is not an insert builder")
	}

	// 添加RETURNING子句获取ID
	query, args := insertBuilder.Returning(m.pk).Build()

	var id int64
	err := m.conn.QueryRow(&id, query, args...)
	if err != nil {
		return 0, fmt.Errorf("insert error: %v", err)
	}

	return id, nil
}
