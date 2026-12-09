package calldao

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/entity/call"
)

func ListCallScreenshotsByOrderId(orderId uint64, pageIndex, pageSize int) (int, []*entity.CallScreenshot) {
	list := make([]*entity.CallScreenshot, 0)
	if orderId == 0 {
		return 0, list
	}
	if pageIndex <= 0 {
		pageIndex = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	ctx := gctx.New()
	m := g.Model(string(entity.TbCallScreenshot)).Ctx(ctx).
		Where(string(entity.CallScreenshotOrderId)+" = ?", orderId)
	total, err := m.Clone().Count()
	if err != nil || total == 0 {
		return 0, list
	}
	_ = m.Order("id desc").Page(pageIndex, pageSize).Scan(&list)
	return total, list
}

// DeleteCallScreenshotsByImagePrefix 删除某一周目录下已入库的截屏记录。
func DeleteCallScreenshotsByImagePrefix(prefix string) error {
	prefix = strings.Trim(strings.ReplaceAll(prefix, "\\", "/"), "/")
	if !strings.HasPrefix(prefix, "call-screenshot/") || strings.Contains(prefix, "..") {
		return nil
	}
	_, err := g.Model(string(entity.TbCallScreenshot)).Ctx(gctx.New()).
		Where(string(entity.CallScreenshotImagePath)+" LIKE ?", prefix+"/%").
		Delete()
	return err
}
