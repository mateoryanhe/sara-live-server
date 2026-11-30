import {definePageMessagesFromEn} from './_define'

const zh = {
  pageDesc:
    '向指定用户推送 WebSocket cmd=47（直播间游戏赢钱广播）。须选择已上架游戏；payload 中的 roomId 取自用户当前 game_live_room_id（未在房内可能为 0）。',
  userId: '用户 ID',
  userIdPlaceholder: '请输入用户 ID',
  winAmount: '赢钱金额',
  winAmountPlaceholder: '金币数量',
  gameCode: '上架游戏',
  gameCodePlaceholder: '选择上架游戏',
  push: '推送',
  pushSuccess: '推送已发送',
  pushFailed: '推送失败',
  liveRoomIdHint: '关联直播间 ID：{id}',
  loadGamesFailed: '加载上架游戏失败',
}

export const gameWinPushMockMessages = definePageMessagesFromEn(zh, {
  pageDesc:
    'Push WebSocket cmd=47 (game win) to a user. Pick an on-shelf game; roomId from game_live_room_id (0 if not in a room).',
  userId: 'User ID',
  userIdPlaceholder: 'Enter user ID',
  winAmount: 'Win amount',
  winAmountPlaceholder: 'Gold amount',
  gameCode: 'On-shelf game',
  gameCodePlaceholder: 'Select game',
  push: 'Push',
  pushSuccess: 'Push sent',
  pushFailed: 'Push failed',
  liveRoomIdHint: 'Live room ID: {id}',
  loadGamesFailed: 'Failed to load shelf games',
})