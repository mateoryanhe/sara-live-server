package attrreport

import (
	"context"
	"strings"

	userentity "xr-game-server/entity/user"
	"xr-game-server/dao/userattributionreportdao"
)

// AttributionSubmitJob submitAttribution 异步任务载荷(在 HTTP 返回前从 ctx/Body 拷贝).
type AttributionSubmitJob struct {
	UserId             uint64
	PackageName        string
	AttributionEnabled bool
	AppsFlyerDevKey    string
	Source             string
	MediaSource        string
	Campaign           string
	CreativeId         string
	WebViewUserAgent   string
	AdvertisingId      string
}

// ProcessAttributionSubmit syndb 入库、刷新 AF 内存快照(不打 TJ CompleteRegistration).
func ProcessAttributionSubmit(ctx context.Context, job *AttributionSubmitJob) {
	if job == nil || job.UserId == 0 {
		return
	}
	row := userentity.NewUserAttributionReport(
		job.UserId,
		job.PackageName,
		job.AttributionEnabled,
		strings.TrimSpace(job.AppsFlyerDevKey),
		strings.TrimSpace(job.Source),
		strings.TrimSpace(job.MediaSource),
		strings.TrimSpace(job.Campaign),
		strings.TrimSpace(job.CreativeId),
		strings.TrimSpace(job.WebViewUserAgent),
		strings.TrimSpace(job.AdvertisingId),
	)
	userattributionreportdao.PublishLatestUserAttribution(row)
}