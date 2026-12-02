package mivya

import (
	"xr-game-server/controller"
	"xr-game-server/core/httpserver"
)

// registerMivyaOnlyRoutes 仅 Mivya、无旧 App 路径的接口(由 routes_gen.Init 末尾调用).
func registerMivyaOnlyRoutes() {
	httpserver.RegAppRouteGroup("/mivya/tracker", []httpserver.AppRoute{
		{
			Path:    "/signalAppsFlyerPurchaseStage",
			Handler: jsonHandler((&controller.AppsFlyerAppController{}).ReportAppsFlyerPurchaseStage),
		},
	})
}
