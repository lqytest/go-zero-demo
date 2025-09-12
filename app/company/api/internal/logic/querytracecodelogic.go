package logic

import (
	"context"

	"shangmatong/app/company/api/internal/svc"
	"shangmatong/app/company/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryTraceCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryTraceCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryTraceCodeLogic {
	return &QueryTraceCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryTraceCodeLogic) QueryTraceCode(req *types.QueryTraceCodeReq) (resp *types.QueryTraceCodeResp, err error) {
	// todo: add your logic here and delete this line

	return
}
