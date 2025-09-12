package tracerpclogic

import (
	"context"

	"shangmatong/app/company/rpc/internal/svc"
	"shangmatong/app/company/rpc/pb/tracerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateTraceCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGenerateTraceCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateTraceCodeLogic {
	return &GenerateTraceCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GenerateTraceCodeLogic) GenerateTraceCode(in *tracerpc.GenerateTraceCodeReq) (*tracerpc.GenerateTraceCodeResp, error) {
	// todo: add your logic here and delete this line

	return &tracerpc.GenerateTraceCodeResp{}, nil
}
