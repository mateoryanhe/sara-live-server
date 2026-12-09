package calldto

import "github.com/gogf/gf/v2/frame/g"

// GetCallScreenshotIntervalReq 查询 1v1 通话截屏间隔。只读直播配置内存，不查库。
type GetCallScreenshotIntervalReq struct {
	g.Meta `path:"/getCallScreenshotInterval" method:"post" summary:"查询1v1截屏频率" tags:"通话"`
}

// GetCallScreenshotIntervalRes 截屏间隔，单位秒。
type GetCallScreenshotIntervalRes struct {
	IntervalSeconds uint32 `json:"intervalSeconds" dc:"1v1通话截屏间隔(秒),默认40"`
}
