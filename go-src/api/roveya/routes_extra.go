package roveya

import (
	"xr-game-server/controller"
	"xr-game-server/core/httpserver"
)

// registerRoveyaOnlyRoutes 仅 Roveya、无旧 App 路径的接口(由 routes_gen.Init 末尾调用).
func registerRoveyaOnlyRoutes() {
	httpserver.RegAppRouteGroup("/roveya/trace", []httpserver.AppRoute{
		{
			Path:    "/rvSignalAppsFlyerPurchaseStage",
			Handler: jsonHandler((&controller.AppsFlyerAppController{}).ReportAppsFlyerPurchaseStage),
		},
	})
}