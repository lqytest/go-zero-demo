package tracerpclogic

import (
	"context"

	"shangmatong/app/company/rpc/internal/svc"
	"shangmatong/app/company/rpc/pb/tracerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryTraceCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryTraceCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryTraceCodeLogic {
	return &QueryTraceCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *QueryTraceCodeLogic) QueryTraceCode(in *tracerpc.QueryTraceCodeReq) (*tracerpc.QueryTraceCodeResp, error) {
	// todo: add your logic here and delete this line

	return &tracerpc.QueryTraceCodeResp{}, nil
}
