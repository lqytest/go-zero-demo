package base

import (
	"fmt"
	"strings"
)

// DmInsertBuilder 插入语句构建器接口
type DmInsertBuilder interface {
	Columns(columns ...string) DmInsertBuilder
	Values(values ...interface{}) DmInsertBuilder
	BatchValues(valuesList ...[]interface{}) DmInsertBuilder
	OnConflictUpdate(conflictColumns []string, updateColumns []string) DmInsertBuilder
	Build() (string, []interface{})
	Returning(columns ...string) DmInsertBuilder // 新增返回列方法
}

type dmInsertBuilder struct {
	table          string
	columns        []string
	values         [][]interface{}
	conflictConfig *conflictUpdate
	returningCols  []string // 新增返回列字段
}

type conflictUpdate struct {
	columns       []string
	updateColumns []string
}

// NewInsertBuilder 创建插入构建器
func NewInsertBuilder(table string) DmInsertBuilder {
	return &dmInsertBuilder{
		table:   table,
		columns: make([]string, 0),
		values:  make([][]interface{}, 0),
	}
}

// Returning 设置返回列
func (i *dmInsertBuilder) Returning(columns ...string) DmInsertBuilder {
	i.returningCols = columns
	return i
}

// Columns 设置插入列
func (i *dmInsertBuilder) Columns(columns ...string) DmInsertBuilder {
	i.columns = columns
	return i
}

// Values 设置单行值
func (i *dmInsertBuilder) Values(values ...interface{}) DmInsertBuilder {
	i.values = append(i.values, values)
	return i
}

// BatchValues 设置批量值
func (i *dmInsertBuilder) BatchValues(valuesList ...[]interface{}) DmInsertBuilder {
	i.values = append(i.values, valuesList...)
	return i
}

// OnConflictUpdate 设置冲突更新
func (i *dmInsertBuilder) OnConflictUpdate(conflictColumns []string, updateColumns []string) DmInsertBuilder {
	i.conflictConfig = &conflictUpdate{
		columns:       conflictColumns,
		updateColumns: updateColumns,
	}
	return i
}

// Build 构建插入语句
func (i *dmInsertBuilder) Build() (string, []interface{}) {
	if len(i.columns) == 0 || len(i.values) == 0 {
		return "", nil
	}

	// 构建列部分
	quotedColumns := make([]string, len(i.columns))
	for idx, col := range i.columns {
		quotedColumns[idx] = fmt.Sprintf(`"%s"`, col)
	}
	columnsPart := strings.Join(quotedColumns, ", ")

	// 构建值部分
	var placeholders []string
	var allValues []interface{}

	for _, valueSet := range i.values {
		placeholders = append(placeholders, fmt.Sprintf("(%s)", strings.Repeat("?, ", len(i.columns)-1)+"?"))
		allValues = append(allValues, valueSet...)
	}
	valuesPart := strings.Join(placeholders, ", ")

	// 基础插入语句
	sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s",
		i.table,
		columnsPart,
		valuesPart)

	// 冲突更新部分
	if i.conflictConfig != nil {
		var updates []string
		for _, col := range i.conflictConfig.updateColumns {
			quotedCol := fmt.Sprintf(`"%s"`, strings.ToUpper(col))
			updates = append(updates, fmt.Sprintf("%s = EXCLUDED.%s", quotedCol, quotedCol))
		}

		sql += fmt.Sprintf(" ON DUPLICATE KEY UPDATE %s", strings.Join(updates, ", "))
	}

	// 添加RETURNING子句
	if len(i.returningCols) > 0 {
		quotedReturnCols := make([]string, len(i.returningCols))
		for idx, col := range i.returningCols {
			quotedReturnCols[idx] = fmt.Sprintf(`"%s"`, strings.ToUpper(col))
		}
		sql += fmt.Sprintf(" RETURNING %s", strings.Join(quotedReturnCols, ", "))
	}

	return sql, allValues
}
