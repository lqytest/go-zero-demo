package base

import (
	"database/sql"

	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type BaseModel struct {
	table string
	conn  sqlx.SqlConn
}

func NewBaseModel(conn sqlx.SqlConn, table string) *BaseModel {
	return &BaseModel{
		table: table,
		conn:  conn,
	}
}

// 创建基础查询builder
func (m *BaseModel) selectBuilder(fields ...string) squirrel.SelectBuilder {
	if len(fields) == 0 {
		fields = []string{"*"}
	}
	return squirrel.Select(fields...).From(m.table).PlaceholderFormat(squirrel.Question)
}

// 查询方法
func (m *BaseModel) FindOne(dest interface{}, where squirrel.Sqlizer, fields ...string) error {

	query, args, err := m.selectBuilder(fields...).Where(where).Limit(1).ToSql()
	if err != nil {
		return err
	}
	return m.conn.QueryRow(dest, query, args...)
}

func (m *BaseModel) FindAll(dest interface{}, where squirrel.Sqlizer, orderBy string, limit uint64, fields ...string) error {
	builder := m.selectBuilder(fields...).Where(where)

	if orderBy != "" {
		builder = builder.OrderBy(orderBy)
	}

	if limit > 0 {
		builder = builder.Limit(limit)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}
	return m.conn.QueryRows(dest, query, args...)
}

func (m *BaseModel) FindPage(dest interface{}, where squirrel.Sqlizer, orderBy string, page, pageSize uint64, fields ...string) error {
	offset := (page - 1) * pageSize
	builder := m.selectBuilder(fields...).Where(where).Offset(offset).Limit(pageSize)

	if orderBy != "" {
		builder = builder.OrderBy(orderBy)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}
	return m.conn.QueryRows(dest, query, args...)
}

func (m *BaseModel) Count(where squirrel.Sqlizer) (int64, error) {
	var count int64
	query, args, err := squirrel.Select("COUNT(*)").From(m.table).Where(where).ToSql()
	if err != nil {
		return 0, err
	}
	err = m.conn.QueryRow(&count, query, args...)
	return count, err
}

// 插入方法
func (m *BaseModel) Insert(data map[string]interface{}) (sql.Result, error) {
	query, args, err := squirrel.Insert(m.table).SetMap(data).ToSql()
	if err != nil {
		return nil, err
	}
	return m.conn.Exec(query, args...)
}

func (m *BaseModel) BatchInsert(columns []string, data [][]interface{}) (sql.Result, error) {
	builder := squirrel.Insert(m.table).Columns(columns...)
	for _, row := range data {
		builder = builder.Values(row...)
	}
	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}
	return m.conn.Exec(query, args...)
}

// 更新方法
func (m *BaseModel) Update(data map[string]interface{}, where squirrel.Sqlizer) (sql.Result, error) {
	query, args, err := squirrel.Update(m.table).SetMap(data).Where(where).ToSql()
	if err != nil {
		return nil, err
	}
	return m.conn.Exec(query, args...)
}

func (m *BaseModel) Increment(column string, amount int, where squirrel.Sqlizer) (sql.Result, error) {
	query, args, err := squirrel.Update(m.table).
		Set(column, squirrel.Expr(column+" + ?", amount)).
		Where(where).
		ToSql()
	if err != nil {
		return nil, err
	}
	return m.conn.Exec(query, args...)
}

// 删除方法
func (m *BaseModel) Delete(where squirrel.Sqlizer) (sql.Result, error) {
	query, args, err := squirrel.Delete(m.table).Where(where).ToSql()
	if err != nil {
		return nil, err
	}
	return m.conn.Exec(query, args...)
}

// 高级查询
func (m *BaseModel) FindWithCondition(dest interface{}, fn func(builder squirrel.SelectBuilder) squirrel.SelectBuilder) error {
	builder := fn(m.selectBuilder())
	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}
	return m.conn.QueryRows(dest, query, args...)
}

// 事务支持
func (m *BaseModel) ExecTx(fn func(sqlx.Session) error) error {
	return m.conn.Transact(fn)
}
