package userinfo

import (
	"context"

	"xr-game-server/constants/anchorworkstatus"
	"xr-game-server/core/httpserver"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/userinfodto"
	"xr-game-server/errercode"
)

// ReportAnchorWorkStatus 主播本人上报工作/离线状态.
func ReportAnchorWorkStatus(ctx context.Context, req *userinfodto.ReportAnchorWorkStatusReq) (*userinfodto.ReportAnchorWorkStatusRes, error) {
	if req == nil || !anchorworkstatus.IsValid(req.Status) {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	userId := httpserver.GetAuthId(ctx)
	if userId == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	info := userinfodao.GetUserInfoByUserId(userId)
	if info == nil || !info.IsAnchor() {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if liveroomdao.GetOneToOneRoomFromDB(userId) == nil {
		return nil, errercode.CreateCode(errercode.AnchorWorkStatusOneToOneRequired)
	}
	if !liveroomdao.SetOneToOneRoomAnchorWorkStatus(userId, req.Status) {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	return &userinfodto.ReportAnchorWorkStatusRes{Status: req.Status}, nil
}