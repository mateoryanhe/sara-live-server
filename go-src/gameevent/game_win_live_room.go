package gameevent

import "xr-game-server/core/event"

const (
	// GameWinLiveRoomBroadcastEvent 用户在直播间内游戏派彩赢钱,向房间内在线用户广播
	GameWinLiveRoomBroadcastEvent event.Type = "GameWinLiveRoomBroadcastEvent"
)

// GameWinLiveRoomBroadcastEventData 游戏赢钱直播间推送载荷源数据
type GameWinLiveRoomBroadcastEventData struct {
	LiveRoomId uint64
	UserId     uint64
	Nickname   string
	GameId     string
	GameName   string
	WinAmount  float64
}

func NewGameWinLiveRoomBroadcastEventData(
	liveRoomId, userId uint64,
	nickname, gameId, gameName string,
	winAmount float64,
) *GameWinLiveRoomBroadcastEventData {
	return &GameWinLiveRoomBroadcastEventData{
		LiveRoomId: liveRoomId,
		UserId:     userId,
		Nickname:   nickname,
		GameId:     gameId,
		GameName:   gameName,
		WinAmount:  winAmount,
	}
}