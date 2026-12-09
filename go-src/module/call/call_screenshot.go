package call

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/guid"
	"xr-game-server/core/event"
	"xr-game-server/core/httpserver"
	"xr-game-server/core/xrpool"
	"xr-game-server/core/xrtime"
	"xr-game-server/dao/calldao"
	"xr-game-server/dto/calldto"
	"xr-game-server/entity/call"
	"xr-game-server/errercode"
	"xr-game-server/gameevent"
	"xr-game-server/module/livecfg"
	"xr-game-server/module/upload"
)

const callScreenshotStoreRoot = "call-screenshot"

func initCallScreenshotCleanup() {
	event.Sub(gameevent.WeekTue0Event, onWeekTue0DeleteCallScreenshots)
}

func onWeekTue0DeleteCallScreenshots(_ any) {
	ctx := gctx.New()
	prefix := previousCallScreenshotWeekDir(time.Now())
	n, err := upload.DeleteStoredPrefix(prefix)
	if dbErr := calldao.DeleteCallScreenshotsByImagePrefix(prefix); dbErr != nil && err == nil {
		err = dbErr
	}
	if err != nil {
		g.Log().Warningf(ctx, "删除上周1v1截屏目录失败 prefix=%s deleted=%d err=%v", prefix, n, err)
		return
	}
	g.Log().Infof(ctx, "删除上周1v1截屏目录 prefix=%s deleted=%d", prefix, n)
}

// SaveCallScreenshot 校验通过后把写云桶和入库丢进协程池，请求不等待云桶。
// 返回的 imageUrl 是即将写入的地址，对象和库记录在池里完成后才可用。
func SaveCallScreenshot(ctx context.Context, orderId uint64, fileName string, data []byte) (*calldto.SaveCallScreenshotRes, error) {
	userId := httpserver.GetAuthId(ctx)
	if userId == 0 {
		return nil, errercode.CreateCode(errercode.EmptyUserId)
	}
	if orderId == 0 || len(data) == 0 || !isImageExt(fileName) {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	maxSize := upload.GetAppImageMaxSize()
	if maxSize > 0 && uint64(len(data)) > maxSize {
		return nil, errercode.CreateCode(errercode.AppImageFileTooLarge)
	}
	order := calldao.GetOrderById(orderId)
	if order == nil {
		return nil, errercode.CreateCode(errercode.CallOrderNonExist)
	}
	if order.CallerId != userId && order.ReceiverId != userId {
		return nil, errercode.CreateCode(errercode.NoPermission)
	}

	ext := strings.ToLower(filepath.Ext(fileName))
	orderID := order.ID
	dst := callScreenshotWeekDir(time.Now()) + "/" + strconv.FormatUint(orderID, 10) + "/" + guid.S() + ext
	anchorId, _, _ := resolveRoomCallPartyIds(order.CallerId, order.ReceiverId)
	fileBytes := data
	// 请求返回后原 ctx 会取消，池任务用独立 ctx，避免写云桶被掐掉。
	xrpool.AddWithRecover(gctx.New(), func(poolCtx context.Context) {
		if err := upload.SaveUploadedFileBytes(dst, fileBytes); err != nil {
			upload.DeleteUploadedFile(dst)
			g.Log().Warningf(poolCtx, "保存1v1截屏失败 orderId=%d path=%s err=%v", orderID, dst, err)
			return
		}
		entity.NewCallScreenshot(orderID, anchorId, userId, dst)
	})
	return &calldto.SaveCallScreenshotRes{
		Success:  true,
		OrderId:  strconv.FormatUint(orderID, 10),
		ImageUrl: upload.GetUrlByName(dst),
	}, nil
}

// GetCallScreenshotInterval 给 App 查询截屏频率，只读直播配置内存。
func GetCallScreenshotInterval(_ context.Context, _ *calldto.GetCallScreenshotIntervalReq) (*calldto.GetCallScreenshotIntervalRes, error) {
	return &calldto.GetCallScreenshotIntervalRes{
		IntervalSeconds: livecfg.GetCallScreenshotIntervalSeconds(),
	}, nil
}

func callScreenshotWeekDir(t time.Time) string {
	return callScreenshotStoreRoot + "/" + xrtime.WeekStart(t).Format("20060102")
}

func previousCallScreenshotWeekDir(t time.Time) string {
	return callScreenshotWeekDir(xrtime.WeekStart(t).AddDate(0, 0, -1))
}

func isImageExt(name string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(name))) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return true
	default:
		return false
	}
}
