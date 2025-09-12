package tracerpclogic

import (
	"context"

	"shangmatong/app/company/rpc/internal/svc"
	"shangmatong/app/company/rpc/pb/tracerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCodeStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateCodeStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCodeStatusLogic {
	return &UpdateCodeStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateCodeStatusLogic) UpdateCodeStatus(in *tracerpc.UpdateCodeStatusReq) (*tracerpc.UpdateCodeStatusResp, error) {
	// todo: add your logic here and delete this line

	return &tracerpc.UpdateCodeStatusResp{}, nil
}
