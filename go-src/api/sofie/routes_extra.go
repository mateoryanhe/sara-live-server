package sofie

import (
	"xr-game-server/controller"
	"xr-game-server/core/httpserver"
)

// registerSofieOnlyRoutes 仅 Sofie、无旧 App 路径的接口(由 routes_gen.Init 末尾调用).
func registerSofieOnlyRoutes() {
	httpserver.RegAppRouteGroup("/sofie/attribution", []httpserver.AppRoute{
		{
			Path:    "/reportAppsFlyerPurchaseStage",
			Handler: jsonHandler((&controller.AppsFlyerAppController{}).ReportAppsFlyerPurchaseStage),
		},
	})
}