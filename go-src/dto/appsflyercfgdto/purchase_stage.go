package appsflyercfgdto

import "github.com/gogf/gf/v2/frame/g"

// ReportAppsFlyerPurchaseStageReq Sofie 专用: POST /sofie/attribution/reportAppsFlyerPurchaseStage
type ReportAppsFlyerPurchaseStageReq struct {
	g.Meta `path:"/reportAppsFlyerPurchaseStage" method:"post" summary:"上报AppsFlyer购买阶段(占位)" tags:"AppsFlyer配置"`
}

type ReportAppsFlyerPurchaseStageRes struct {
	Success bool `json:"success"`
}