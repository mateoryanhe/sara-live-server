package calldto

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// SaveCallScreenshotReq 存储 1v1 通话截屏。multipart 直接上传图片，不走单独的图片地址。
type SaveCallScreenshotReq struct {
	g.Meta  `path:"/saveCallScreenshot" method:"post" mime:"multipart/form-data" summary:"存储1v1通话截屏" tags:"通话"`
	OrderId uint64            `json:"orderId" dc:"通话订单ID"`
	File    *ghttp.UploadFile `json:"file" type:"file" v:"required#请选择截屏图片" dc:"截屏图片文件"`
}

// SaveCallScreenshotRes 校验通过后立即返回。imageUrl 是即将写入的地址，云桶和入库在协程池里完成。
type SaveCallScreenshotRes struct {
	Success  bool   `json:"success"`
	OrderId  string `json:"orderId" dc:"通话订单ID"`
	ImageUrl string `json:"imageUrl" dc:"即将写入的本周目录截屏地址"`
}
