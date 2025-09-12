package sys

import (
	"context"
	"shangmatong/app/data/model"

	"shangmatong/app/data/api/internal/svc"
	"shangmatong/app/data/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCreateLogic {
	return &UserCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserCreateLogic) UserCreate(req *types.CreateReq) (resp *types.CreatResp, err error) {

	user := &model.TestUser{
		Username:   req.UserName,
		Email:      req.Email,
		Age:        req.Age,
		CreateTime: req.CreateTime,
	}

	_, err = l.svcCtx.TestUserModel.Insert(l.ctx, user)
	if err != nil {
		return nil, err
	}

	return &types.CreatResp{
		Id: 1,
	}, nil
}
