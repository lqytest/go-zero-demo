package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"shangmatong/app/company/api/internal/logic"
	"shangmatong/app/company/api/internal/svc"
	"shangmatong/app/company/api/internal/types"
)

func UpdateCodeStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateCodeStatusReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewUpdateCodeStatusLogic(r.Context(), svcCtx)
		resp, err := l.UpdateCodeStatus(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
