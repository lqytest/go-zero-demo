package logic

import (
	"context"
	"database/sql"
	"shangmatong/app/company/model/user"

	"shangmatong/app/company/api/internal/svc"
	"shangmatong/app/company/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCodeStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateCodeStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCodeStatusLogic {
	return &UpdateCodeStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCodeStatusLogic) UpdateCodeStatus(req *types.UpdateCodeStatusReq) (resp *user.UserWithProfile, err error) {
	// todo: add your logic here and delete this line

	_, err = l.svcCtx.UserModel.CreateUserWithProfileTx(l.ctx, &user.User{
		Username: sql.NullString{
			String: "test",
			Valid:  true,
		},
		Password: sql.NullString{
			String: "123456",
			Valid:  true,
		},
	}, &user.UserProfile{
		UserId: 18,
		Avatar: sql.NullString{
			String: "http://www.baidu.com",
			Valid:  true,
		},
		Phone: sql.NullString{
			String: "13800138000",
			Valid:  true,
		},
	})
	if err != nil {
		logx.Error(err)
		return nil, err
	}

	res, err := l.svcCtx.UserModel.FindUserWithProfile(l.ctx, 6)
	if err != nil {
		logx.Error(err)
		return nil, err
	}
	return res, nil
}
