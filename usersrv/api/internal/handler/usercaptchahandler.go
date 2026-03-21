// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/ronincoder666/goim/usersrv/api/internal/logic"
	"github.com/ronincoder666/goim/usersrv/api/internal/svc"
	"github.com/ronincoder666/goim/usersrv/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func userCaptchaHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserCaptchaReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewUserCaptchaLogic(r.Context(), svcCtx)
		resp, err := l.UserCaptcha(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
