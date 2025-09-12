package tracerpclogic

import (
	"context"

	"shangmatong/app/company/rpc/internal/svc"
	"shangmatong/app/company/rpc/pb/tracerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type AuditTraceCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAuditTraceCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuditTraceCodeLogic {
	return &AuditTraceCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AuditTraceCodeLogic) AuditTraceCode(in *tracerpc.AuditTraceCodeReq) (*tracerpc.AuditTraceCodeResp, error) {
	// todo: add your logic here and delete this line

	return &tracerpc.AuditTraceCodeResp{}, nil
}
