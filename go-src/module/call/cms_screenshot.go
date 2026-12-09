package call

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/calldao"
	"xr-game-server/dto/calldto"
	"xr-game-server/module/upload"
)

// GetCMSCallScreenshotList CMS按订单查询截屏。
func GetCMSCallScreenshotList(_ context.Context, req *calldto.CMSCallScreenshotListReq) (*httpserver.CMSQueryResp, error) {
	total, rows := calldao.ListCallScreenshotsByOrderId(req.OrderId, req.PageIndex, req.PageSize)
	list := make([]*calldto.CMSCallScreenshotItem, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		list = append(list, &calldto.CMSCallScreenshotItem{
			Id:         row.ID,
			OrderId:    row.OrderId,
			AnchorId:   row.AnchorId,
			ReporterId: row.ReporterId,
			ImageUrl:   upload.GetUrlByName(row.ImagePath),
			CreatedAt:  row.CreatedAt,
		})
	}
	return httpserver.NewCMSQueryResp(total, list), nil
}
