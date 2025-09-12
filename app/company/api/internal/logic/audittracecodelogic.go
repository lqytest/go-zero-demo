package logic

import (
	"context"

	"shangmatong/app/company/api/internal/svc"
	"shangmatong/app/company/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AuditTraceCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAuditTraceCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuditTraceCodeLogic {
	return &AuditTraceCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AuditTraceCodeLogic) AuditTraceCode(req *types.AuditTraceCodeReq) (resp *types.AuditTraceCodeResp, err error) {
	// todo: add your logic here and delete this line

	return
}
