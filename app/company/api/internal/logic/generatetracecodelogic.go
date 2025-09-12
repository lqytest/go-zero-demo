package logic

import (
	"context"

	"shangmatong/app/company/api/internal/svc"
	"shangmatong/app/company/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateTraceCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGenerateTraceCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateTraceCodeLogic {
	return &GenerateTraceCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GenerateTraceCodeLogic) GenerateTraceCode(req *types.GenerateTraceCodeReq) (resp *types.GenerateTraceCodeResp, err error) {
	// todo: add your logic here and delete this line

	return
}
