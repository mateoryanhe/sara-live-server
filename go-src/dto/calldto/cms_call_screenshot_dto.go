package calldto

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/core/httpserver"
)

// CMSCallScreenshotListReq CMS按订单分页查询1v1截屏
type CMSCallScreenshotListReq struct {
	g.Meta `path:"/cmsCallScreenshotList" method:"post" summary:"CMS按订单查询1v1截屏" tags:"视频通话日志"`
	httpserver.CMSQueryReq
	OrderId uint64 `json:"orderId,string" v:"required|min:1#订单ID不能为空|订单ID无效" dc:"通话订单ID"`
}

// CMSCallScreenshotItem CMS截屏项
type CMSCallScreenshotItem struct {
	Id         uint64    `json:"id,string"`
	OrderId    uint64    `json:"orderId,string"`
	AnchorId   uint64    `json:"anchorId,string"`
	ReporterId uint64    `json:"reporterId,string"`
	ImageUrl   string    `json:"imageUrl"`
	CreatedAt  time.Time `json:"createdAt"`
}
