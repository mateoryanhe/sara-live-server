package game

import (
	"context"
	"strings"

	"xr-game-server/constants/cmd"
	"xr-game-server/core/push"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dao/gamebetdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/gameplatformdto"
	"xr-game-server/dto/liveroomdto"
	"xr-game-server/errercode"
)

// CMSMockGameWinPush CMS 测试: 向指定用户推送 cmd=47 游戏赢钱.
func CMSMockGameWinPush(_ context.Context, req *gameplatformdto.CMSMockGameWinPushReq) (*gameplatformdto.CMSMockGameWinPushRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	userId := req.UserId
	if userId == 0 {
		return nil, errercode.CreateCode(errercode.EmptyUserId)
	}
	if req.WinAmount <= 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	gameCode := strings.TrimSpace(req.GameCode)
	if gameCode == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	info := userinfodao.FindUserInfoByUserId(userId)
	if info == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	cfg := cfgdao.GetGameCfgByGameCode(gameCode)
	if cfg == nil || cfg.ID == 0 {
		return nil, errercode.CreateCode(errercode.GameCfgNonExist)
	}

	nickname := strings.TrimSpace(info.Nickname)
	gameName := strings.TrimSpace(cfg.LiveGameName)
	if gameName == "" {
		gameName = strings.TrimSpace(cfg.NameEn)
	}
	if gameName == "" {
		gameName = gameCode
	}
	liveRoomID, _ := gamebetdao.ResolveAudienceLiveContext(userId)

	payload := &liveroomdto.GameWinPushItem{
		RoomId:    liveRoomID,
		UserId:    userId,
		Nickname:  nickname,
		GameId:    gameCode,
		GameName:  gameName,
		WinAmount: req.WinAmount,
	}
	push.Data(userId, cmd.LiveRoomGameWin, payload)

	return &gameplatformdto.CMSMockGameWinPushRes{
		Success:    true,
		LiveRoomId: liveRoomID,
	}, nil
}