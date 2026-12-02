package game

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/module/livecfg"
	"xr-game-server/dto/gameplatformdto"
	"xr-game-server/entity/game"
	userentity "xr-game-server/entity/user"
)

const (
	appGameListDefaultPageSize = 20
	appGameListMaxPageSize     = 100
)

// GetAppGameList App 端分页查询已上架游戏(读 game_cfgs 永久缓存).
func GetAppGameList(ctx context.Context, req *gameplatformdto.AppGameListReq) (*gameplatformdto.AppGameListRes, error) {
	pageIndex, pageSize := normalizeAppGameListPage(0, 0)
	if req != nil {
		pageIndex, pageSize = normalizeAppGameListPage(req.PageIndex, req.PageSize)
	}

	userId := httpserver.GetAuthId(ctx)
	if cfgdao.GameListRequireRechargeFromMemory() {
		// 主播身份(普通/高级/机器人主播)不受「需充值可见」限制，永远可见游戏列表
		if info := userinfodao.GetUserInfoByUserId(userId); info == nil || !userentity.UserTypeIsAnchor(info.UserType) {
			if !userinfodao.UserAccountFirstRechargeDone(userId) {
				return emptyAppGameListRes(pageIndex, pageSize), nil
			}
		}
	}
	if livecfg.ShouldHideAppGameListForUser(ctx, userId) {
		return emptyAppGameListRes(pageIndex, pageSize), nil
	}

	all := GetAllOnShelfGamesFromMemory()
	total := len(all)
	start, end := appGameListPageRange(total, pageIndex, pageSize)

	list := make([]*gameplatformdto.AppGameListItem, 0, end-start)
	for _, row := range all[start:end] {
		if row == nil {
			continue
		}
		list = append(list, toAppGameListItem(row))
	}
	return &gameplatformdto.AppGameListRes{
		Total:     total,
		PageIndex: pageIndex,
		PageSize:  pageSize,
		List:      list,
	}, nil
}

func emptyAppGameListRes(pageIndex, pageSize int) *gameplatformdto.AppGameListRes {
	return &gameplatformdto.AppGameListRes{
		Total:     0,
		PageIndex: pageIndex,
		PageSize:  pageSize,
		List:      []*gameplatformdto.AppGameListItem{},
	}
}

func toAppGameListItem(row *entity.GameCfg) *gameplatformdto.AppGameListItem {
	return &gameplatformdto.AppGameListItem{
		GameCode: row.GameCode,
		NameEn:   ResolveAppGameName(row),
		Cover:    ResolveAppGameCover(row),
		Platform: row.Platform,
	}
}

func normalizeAppGameListPage(pageIndex, pageSize int) (int, int) {
	if pageIndex <= 0 {
		pageIndex = 1
	}
	if pageSize <= 0 {
		pageSize = appGameListDefaultPageSize
	}
	if pageSize > appGameListMaxPageSize {
		pageSize = appGameListMaxPageSize
	}
	return pageIndex, pageSize
}

func appGameListPageRange(total, pageIndex, pageSize int) (int, int) {
	start := (pageIndex - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	return start, end
}
