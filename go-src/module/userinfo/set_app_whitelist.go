package userinfo

import (
	"context"

	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/accountdto"
	"xr-game-server/errercode"
)

// SetAppWhitelist CMS 把用户标记为 App 白名单。置真后不再改回。
func SetAppWhitelist(_ context.Context, req *accountdto.SetAppWhitelistReq) (*accountdto.SetAppWhitelistRes, error) {
	if req == nil || req.AccountId == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if userinfodao.FindUserInfoByUserId(req.AccountId) == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	ext := userinfodao.GetUserExtByUserId(req.AccountId)
	if ext == nil || ext.AppWhitelist {
		return &accountdto.SetAppWhitelistRes{Success: true}, nil
	}
	ext.SetAppWhitelist(true)
	userinfodao.PublishUserExt(ext)
	return &accountdto.SetAppWhitelistRes{Success: true}, nil
}
