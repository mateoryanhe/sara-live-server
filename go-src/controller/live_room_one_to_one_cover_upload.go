package controller

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/module/liveroom"
)

func handleUploadOneToOneCover(r *ghttp.Request) {
	storedName, err := parseAppImageMultipartFile(r.Context(), r)
	if err != nil {
		r.SetError(err)
		return
	}
	res := liveroom.BuildOneToOneCoverUploadRes(storedName)
	httpserver.SetHandlerResponseData(r, res)
}

// HandleUploadOneToOneCover Sofie 等新前缀复用同一套 1v1 封面上传解析。
func HandleUploadOneToOneCover(r *ghttp.Request) {
	handleUploadOneToOneCover(r)
}