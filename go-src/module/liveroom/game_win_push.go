package liveroom

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/constants/cmd"
	"xr-game-server/core/event"
	"xr-game-server/core/push"
	"xr-game-server/core/xrpool"
	"xr-game-server/dto/liveroomdto"
	"xr-game-server/gameevent"
)

func initGameWinPush() {
	event.Sub(gameevent.GameWinLiveRoomBroadcastEvent, onGameWinLiveRoomBroadcastEvent)
}

func onGameWinLiveRoomBroadcastEvent(data any) {
	ev, ok := data.(*gameevent.GameWinLiveRoomBroadcastEventData)
	if !ok || ev == nil || ev.LiveRoomId == 0 || ev.WinAmount <= 0 {
		return
	}
	xrpool.AddWithRecover(gctx.New(), func(ctx context.Context) {
		broadcastGameWinToRoom(ctx, ev)
	})
}

func broadcastGameWinToRoom(_ context.Context, ev *gameevent.GameWinLiveRoomBroadcastEventData) {
	if ev == nil || ev.LiveRoomId == 0 {
		return
	}
	gameName := strings.TrimSpace(ev.GameName)
	if gameName == "" {
		gameName = strings.TrimSpace(ev.GameId)
	}
	payload := &liveroomdto.GameWinPushItem{
		RoomId:    ev.LiveRoomId,
		UserId:    ev.UserId,
		Nickname:  strings.TrimSpace(ev.Nickname),
		GameId:    strings.TrimSpace(ev.GameId),
		GameName:  gameName,
		WinAmount: ev.WinAmount,
	}
	for _, userId := range getOnline(ev.LiveRoomId) {
		push.Data(userId, cmd.LiveRoomGameWin, payload)
	}
	push.Data(ev.LiveRoomId, cmd.LiveRoomGameWin, payload)
}