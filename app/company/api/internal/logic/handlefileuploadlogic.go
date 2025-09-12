package logic

import (
	"context"
	"mime/multipart"

	"shangmatong/app/company/api/internal/svc"
	"shangmatong/app/company/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HandleFileUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleFileUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleFileUploadLogic {
	return &HandleFileUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandleFileUploadLogic) HandleFileUpload(req *types.HandleFileUploadReq, file multipart.File, header *multipart.FileHeader) (resp *types.HandleFileUploadResp, err error) {
	return
}
