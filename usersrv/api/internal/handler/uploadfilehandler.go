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

func UploadFileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 先解析multipart表单，限制最大内存使用
		err := r.ParseMultipartForm(10 << 20) // 10MB最大内存
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		// 获取category参数
		category := r.FormValue("category")
		if category == "" {
			category = "avatar" // 默认分类为头像
		}

		// 获取上传的文件
		file, header, err := r.FormFile("filename")
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer file.Close()

		// 直接传递参数，不通过httpx.Parse
		l := logic.NewUploadFileLogic(r.Context(), svcCtx)
		resp, err := l.UploadFile(&types.UploadFileReq{
			Category: category,
		}, file, header) // 直接传递category，而不是整个req结构体
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
