package livecfg

import (
	"context"

	"xr-game-server/dao/userinfodao"
	userentity "xr-game-server/entity/user"
)

// ShouldHideAppGameListForUser 按直播配置(包名覆盖优先)与用户身份判断是否返回空游戏列表。
func ShouldHideAppGameListForUser(ctx context.Context, userId uint64) bool {
	info := userinfodao.GetUserInfoByUserId(userId)
	isAnchor := info != nil && userentity.UserTypeIsAnchor(info.UserType)
	if isAnchor {
		return AnchorGameListHiddenFor(ctx)
	}
	return AudienceGameListHiddenFor(ctx)
}