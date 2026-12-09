package userinfo

import (
	"context"

	"xr-game-server/dto/userinfodto"
)

// ReportAttribution 保留给 App 调用，直接返回成功，不写库、不更新归因快照。
func ReportAttribution(ctx context.Context, req *userinfodto.ReportAttributionReq) (*userinfodto.ReportAttributionRes, error) {
	return &userinfodto.ReportAttributionRes{Success: true}, nil
}
