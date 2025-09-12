package model

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ TestUserModel = (*customTestUserModel)(nil)

type (
	// TestUserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customTestUserModel.
	TestUserModel interface {
		testUserModel
		withSession(session sqlx.Session) TestUserModel
	}

	customTestUserModel struct {
		*defaultTestUserModel
	}
)

// NewTestUserModel returns a model for the database table.
func NewTestUserModel(conn sqlx.SqlConn) TestUserModel {
	return &customTestUserModel{
		defaultTestUserModel: newTestUserModel(conn),
	}
}

func (m *customTestUserModel) withSession(session sqlx.Session) TestUserModel {
	return NewTestUserModel(sqlx.NewSqlConnFromSession(session))
}
