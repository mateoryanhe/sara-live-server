package liveroom

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"xr-game-server/constants/anchorworkstatus"
	"xr-game-server/constants/country"
	"xr-game-server/constants/userstatus"
	"xr-game-server/core/httpserver"
	"xr-game-server/core/push"
	"xr-game-server/core/xrtimer"
	"xr-game-server/dao/livefollowdao"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dao/userloginlocationdao"
	"xr-game-server/dto/agoradto"
	"xr-game-server/dto/liveroomdto"
	liveentity "xr-game-server/entity/live"
	userentity "xr-game-server/entity/user"
	"xr-game-server/module/agora"
	"xr-game-server/module/ipgeo"
	"xr-game-server/module/livecfg"
	"xr-game-server/module/upload"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

const (
	roomListDefaultPageSize = 20
	roomListMaxPageSize     = 100
	roomListRefreshInterval = 10 * time.Minute

	nearbyLiveRoomDefaultCount = 1
	nearbyLiveRoomMaxCount     = 20
)

var (
	roomListCache      atomic.Value // []*liveentity.LiveRoom
	emptyRoomListCache = make([]*liveentity.LiveRoom, 0)
)

func initRoomList() {
	roomListCache.Store(emptyRoomListCache)
	ctx := gctx.New()
	flushRoomList(ctx)
	xrtimer.AddSingleton(ctx, roomListRefreshInterval, flushRoomList)
}

func flushRoomList(ctx context.Context) {
	_ = ctx
	allData := liveroomdao.GetAllLiveRoom()
	rooms := make([]*liveentity.LiveRoom, 0, len(allData))
	for _, room := range allData {
		if room == nil {
			continue
		}
		userinfodao.GetUserInfoByUserId(room.ID)
		rooms = append(rooms, room)
	}

	onlineCounts := make(map[uint64]int, len(rooms))
	for _, room := range rooms {
		onlineCounts[room.ID] = appAudienceOnlineCount(room.ID, room.LiveRecordId)
	}

	sort.Slice(rooms, func(i, j int) bool {
		return compareLiveRoomsForList(rooms[i], rooms[j], onlineCounts)
	})

	roomListCache.Store(rooms)
}

// RefreshRoomListCache 主动刷新直播间列表缓存
func RefreshRoomListCache(ctx context.Context) {
	flushRoomList(ctx)
}

func isDisabledBotAnchor(anchorId uint64) bool {
	if anchorId == 0 {
		return false
	}
	user := userinfodao.GetUserInfoByUserId(anchorId)
	return user != nil && user.IsBotAnchor() && user.BotAnchorStatus != userentity.BotAnchorStatusEnabled
}

func isDisabledBotAnchorRoom(room *liveentity.LiveRoom) bool {
	if room == nil {
		return false
	}
	return isDisabledBotAnchor(room.ID)
}

// isAnchorLiveRoomBannedOnCache 仅读上架直播间内存缓存判断封禁(不查 live_rooms 库); 未命中缓存视为未封禁。
func isAnchorLiveRoomBannedOnCache(anchorId uint64) bool {
	if anchorId == 0 {
		return false
	}
	return IsRoomBanned(liveroomdao.GetRoomById(anchorId))
}

// filterRoomsForApp App 端列表查询时过滤不可见直播间(封禁/下架/禁用机器人/入口已关闭的房间类型)
func filterRoomsForApp(ctx context.Context, rooms []*liveentity.LiveRoom) []*liveentity.LiveRoom {
	if len(rooms) == 0 {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil || IsRoomBanned(room) || IsRoomOffShelf(room) || isDisabledBotAnchorRoom(room) {
			continue
		}
		if !isRoomVisibleInAppRoomList(ctx, room) {
			continue
		}
		filtered = append(filtered, room)
	}
	return filtered
}

func resolveBotAnchorRoomInfo(anchorId uint64, cloudPlayerVideo string) (isBotAnchor bool, cloudPlayerVideoUrl string) {
	if anchorId > 0 {
		if user := userinfodao.GetUserInfoByUserId(anchorId); user != nil {
			isBotAnchor = user.IsBotAnchor()
		}
	}
	cloudPlayerVideoUrl = upload.ResolveCloudPlayerVideoUrl(cloudPlayerVideo)
	return
}

func compareLiveRoomsForList(a, b *liveentity.LiveRoom, onlineCounts map[uint64]int) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	liveA := a.LiveRecordId > 0
	liveB := b.LiveRecordId > 0
	if liveA != liveB {
		return liveA
	}
	onlineA := onlineCounts[a.ID]
	onlineB := onlineCounts[b.ID]
	if onlineA != onlineB {
		return onlineA > onlineB
	}
	if liveRoomHeartTimeUnix(a) != liveRoomHeartTimeUnix(b) {
		return liveRoomHeartTimeUnix(a) > liveRoomHeartTimeUnix(b)
	}
	return a.ID > b.ID
}

func liveRoomHeartTimeUnix(room *liveentity.LiveRoom) int64 {
	if room == nil || room.HeartTime == nil {
		return 0
	}
	return room.HeartTime.Unix()
}

func toLiveRoomListItem(ctx context.Context, room *liveentity.LiveRoom, userId uint64) *liveroomdto.LiveRoomListItem {
	status := userstatus.LiveRoomStatusClosed
	if room.LiveRecordId > 0 {
		status = userstatus.LiveRoomStatusLive
	}
	cfg := liveroomdao.GetLiveRoomCfgFromCache(room.ID)
	if cfg == nil {
		if room.Status == liveentity.LiveRoomStatusOnShelf {
			cfg = liveroomdao.GetLiveRoomCfg(room.ID)
		} else {
			cfg = liveroomdao.GetLiveRoomCfgForCMS(room.ID)
		}
	}
	item := &liveroomdto.LiveRoomListItem{
		RoomId:   strconv.FormatUint(room.ID, 10),
		GuildId:  strconv.FormatUint(room.GuildId, 10),
		Title:    room.Title,
		Cover:    room.Cover,
		Notice:   room.Notice,
		Status:   status,
		CreateAt: room.CreatedAt.Unix(),
	}
	if cfg != nil {
		item.Category = normalizeLiveRoomCategory(cfg.Category)
		item.VoiceChatMicSeatCount = voiceChatMicSeatCountForAPI(cfg)
		item.Billing = OneToOneVideoCallBillingPerMinute(room.ID)
		item.AllowCallIcon = allowShowCallIcon(ctx, room, cfg, userId)
		if cfg.TagId > 0 {
			item.TagId = strconv.FormatUint(cfg.TagId, 10)
			item.TagName = getRoomTagName(cfg.TagId)
		}
		item.IsBotAnchor, item.CloudPlayerVideo = resolveBotAnchorRoomInfo(room.ID, cfg.CloudPlayerVideo)
		item.IsTest = cfg.IsTest
	}
	if item.Cover != "" {
		item.Cover = upload.GetUrlByName(room.Cover)
	}

	if u := userinfodao.GetUserInfoByUserId(room.ID); u != nil {
		item.AnchorNickname = u.Nickname
		item.AnchorAvatar = upload.ResolveAvatarUrlForUser(room.ID, u.Avatar)
		item.UserType = u.UserType
	}
	item.OnlineCount = appAudienceOnlineCount(room.ID, room.LiveRecordId)

	if userId > 0 {
		channelName := strconv.FormatUint(room.ID, 10)
		role := agoradto.RTCRoleSubscriber
		if userId == room.ID {
			role = agoradto.RTCRolePublisher
		}
		if token, expireAt, err := agora.ResolveChannelToken(userId, channelName, role); err == nil {
			item.AgoraToken = token
			item.AgoraTokenExpireAt = expireAt
		}
	}
	return item
}

func buildLiveRoomListItems(ctx context.Context, rooms []*liveentity.LiveRoom, userId uint64) []*liveroomdto.LiveRoomListItem {
	list := make([]*liveroomdto.LiveRoomListItem, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		list = append(list, toLiveRoomListItem(ctx, room, userId))
	}
	return list
}

func getRoomListCache() []*liveentity.LiveRoom {
	v := roomListCache.Load()
	if v == nil {
		return nil
	}
	list, ok := v.([]*liveentity.LiveRoom)
	if !ok || len(list) == 0 {
		return nil
	}
	return list
}

func filterRoomsByStatus(rooms []*liveentity.LiveRoom, statusFilter int) []*liveentity.LiveRoom {
	if statusFilter == 0 {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		status := userstatus.LiveRoomStatusClosed
		if room.LiveRecordId > 0 {
			status = userstatus.LiveRoomStatusLive
		}
		switch statusFilter {
		case 1:
			if status == userstatus.LiveRoomStatusLive {
				filtered = append(filtered, room)
			}
		case 2:
			if status == userstatus.LiveRoomStatusClosed {
				filtered = append(filtered, room)
			}
		default:
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func matchRoomListKey(anchorId uint64, key, likeKey string) bool {
	if key == "" {
		return true
	}
	if strings.Contains(strconv.FormatUint(anchorId, 10), key) {
		return true
	}
	user := userinfodao.GetUserInfoFromMemory(anchorId)
	if user == nil {
		return false
	}
	return strings.Contains(strings.ToLower(user.Nickname), likeKey)
}

// filterRoomsByKey 按主播ID/昵称模糊过滤; key 为空则原样返回
func filterRoomsByKey(rooms []*liveentity.LiveRoom, key string) []*liveentity.LiveRoom {
	key = strings.TrimSpace(key)
	if key == "" {
		return rooms
	}
	likeKey := strings.ToLower(key)
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if matchRoomListKey(room.ID, key, likeKey) {
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func filterRoomsByQuery(rooms []*liveentity.LiveRoom, tagId uint64, title, notice, key string) []*liveentity.LiveRoom {
	titleKey := strings.ToLower(strings.TrimSpace(title))
	noticeKey := strings.ToLower(strings.TrimSpace(notice))
	key = strings.TrimSpace(key)
	likeKey := strings.ToLower(key)
	if tagId == 0 && titleKey == "" && noticeKey == "" && key == "" {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if tagId > 0 {
			cfg := liveroomdao.GetLiveRoomCfgFromCache(room.ID)
			if cfg == nil || cfg.TagId != tagId {
				continue
			}
		}
		if titleKey != "" && !strings.Contains(strings.ToLower(room.Title), titleKey) {
			continue
		}
		if noticeKey != "" && !strings.Contains(strings.ToLower(room.Notice), noticeKey) {
			continue
		}
		if key != "" && !matchRoomListKey(room.ID, key, likeKey) {
			continue
		}
		filtered = append(filtered, room)
	}
	return filtered
}

func buildFollowingAnchorSet(userId uint64) map[uint64]struct{} {
	set := make(map[uint64]struct{})
	if userId == 0 {
		return set
	}
	followingTotal := userinfodao.GetFollowCount(userId)
	followings := livefollowdao.GetFollowingsByUser(userId, 1, followingTotal)
	for _, f := range followings {
		if f != nil && f.AnchorId > 0 {
			set[f.AnchorId] = struct{}{}
		}
	}
	return set
}

func filterRoomsByFollowing(rooms []*liveentity.LiveRoom, userId uint64) []*liveentity.LiveRoom {
	if userId == 0 {
		return make([]*liveentity.LiveRoom, 0)
	}
	following := buildFollowingAnchorSet(userId)
	if len(following) == 0 {
		return make([]*liveentity.LiveRoom, 0)
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(following))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if _, ok := following[room.ID]; ok {
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func filterRoomsByBlocked(rooms []*liveentity.LiveRoom, userId uint64) []*liveentity.LiveRoom {
	if userId == 0 || len(rooms) == 0 {
		return rooms
	}
	blockedByAnchors := livefollowdao.GetBlockedByAnchorIDSet(userId)
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if livefollowdao.IsBlocked(userId, room.ID) {
			continue
		}
		if _, hidden := blockedByAnchors[room.ID]; hidden {
			continue
		}
		filtered = append(filtered, room)
	}
	return filtered
}

// viewerCanSeeSeniorAnchor App 列表中高级主播对已登录用户可见(含 VIP=0,主播本人始终可见)
func viewerCanSeeSeniorAnchor(viewerUserId, anchorId uint64) bool {
	if anchorId == 0 {
		return false
	}
	if viewerUserId == anchorId {
		return true
	}
	anchor := userinfodao.GetUserInfoByUserId(anchorId)
	if anchor == nil || anchor.UserType != userentity.UserTypeSeniorAnchor {
		return true
	}
	if viewerUserId == 0 {
		return false
	}
	return userinfodao.GetUserInfoByUserId(viewerUserId) != nil
}

// viewerCanSeeSeniorAnchorRoom App 列表中高级主播直播间对已登录用户可见(含 VIP=0,主播本人始终可见)
func viewerCanSeeSeniorAnchorRoom(viewerUserId uint64, room *liveentity.LiveRoom) bool {
	if room == nil {
		return false
	}
	return viewerCanSeeSeniorAnchor(viewerUserId, room.ID)
}

func filterRoomsBySeniorAnchor(rooms []*liveentity.LiveRoom, viewerUserId uint64) []*liveentity.LiveRoom {
	if len(rooms) == 0 {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if viewerCanSeeSeniorAnchorRoom(viewerUserId, room) {
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func normalizeRoomListPage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = roomListDefaultPageSize
	}
	if pageSize > roomListMaxPageSize {
		pageSize = roomListMaxPageSize
	}
	return page, pageSize
}

func roomListPageRange(total, page, pageSize int) (int, int) {
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	return start, end
}

// GetRoomList App 分页查询直播间列表(走内存缓存)
func GetRoomList(ctx context.Context, req *liveroomdto.GetLiveRoomListReq) (*liveroomdto.GetLiveRoomListRes, error) {
	userId := httpserver.GetAuthId(ctx)
	page, pageSize := normalizeRoomListPage(req.Page, req.PageSize)

	cached := filterRoomsForApp(ctx, getRoomListCache())
	if cached == nil {
		return &liveroomdto.GetLiveRoomListRes{
			Total:    0,
			Page:     page,
			PageSize: pageSize,
			List:     make([]*liveroomdto.LiveRoomListItem, 0),
		}, nil
	}

	filtered := filterRoomsByStatus(cached, req.StatusFilter)
	tagId := req.TagId
	switch resolveSpecialRoomTagFilterMode(tagId) {
	case specialRoomTagNameAll:
		tagId = 0
	case specialRoomTagNameMy:
		filtered = filterRoomsByFollowing(filtered, userId)
		tagId = 0
	}
	filtered = filterRoomsByQuery(filtered, tagId, req.Title, req.Notice, req.Key)
	filtered = filterRoomsBySeniorAnchor(filtered, userId)
	filtered = filterRoomsByBlocked(filtered, userId)
	total := len(filtered)
	start, end := roomListPageRange(total, page, pageSize)

	return &liveroomdto.GetLiveRoomListRes{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     buildLiveRoomListItems(ctx, filtered[start:end], userId),
	}, nil
}

// listOnShelfOneToOneRows App 1v1 列表候选：仅 one_to_one_rooms 进程缓存(上架行)。
func listOnShelfOneToOneRows() []*liveentity.OneToOneRoom {
	rows := liveroomdao.GetAllOneToOneRooms()
	out := make([]*liveentity.OneToOneRoom, 0, len(rows))
	for _, row := range rows {
		if row == nil || !row.IsOnShelf() {
			continue
		}
		if isDisabledBotAnchor(row.ID) || isAnchorLiveRoomBannedOnCache(row.ID) {
			continue
		}
		out = append(out, row)
	}
	return out
}

// listOnShelfOneToOneLiveRooms 合并列表等场景：仍关联 live_rooms 资料。
func listOnShelfOneToOneLiveRooms() []*liveentity.LiveRoom {
	rows := liveroomdao.GetAllOneToOneRooms()
	rooms := make([]*liveentity.LiveRoom, 0, len(rows))
	for _, row := range rows {
		if row == nil || !row.IsOnShelf() {
			continue
		}
		room := liveroomdao.ResolveRoom(row.ID)
		if room == nil || IsRoomBanned(room) || isDisabledBotAnchorRoom(room) {
			continue
		}
		rooms = append(rooms, room)
	}
	return rooms
}

func oneToOneWorkStatusFromRow(row *liveentity.OneToOneRoom) uint8 {
	if row == nil || !anchorworkstatus.IsValid(row.AnchorWorkStatus) {
		return anchorworkstatus.Offline
	}
	return row.AnchorWorkStatus
}

func filterOneToOneRowsByKey(rows []*liveentity.OneToOneRoom, key string) []*liveentity.OneToOneRoom {
	key = strings.TrimSpace(key)
	if key == "" {
		return rows
	}
	likeKey := strings.ToLower(key)
	filtered := make([]*liveentity.OneToOneRoom, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if matchRoomListKey(row.ID, key, likeKey) {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

func filterOneToOneRowsByFollowing(rows []*liveentity.OneToOneRoom, userId uint64) []*liveentity.OneToOneRoom {
	if userId == 0 {
		return make([]*liveentity.OneToOneRoom, 0)
	}
	following := buildFollowingAnchorSet(userId)
	if len(following) == 0 {
		return make([]*liveentity.OneToOneRoom, 0)
	}
	filtered := make([]*liveentity.OneToOneRoom, 0, len(following))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if _, ok := following[row.ID]; ok {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

func filterOneToOneRowsBySeniorAnchor(rows []*liveentity.OneToOneRoom, viewerUserId uint64) []*liveentity.OneToOneRoom {
	if len(rows) == 0 {
		return rows
	}
	filtered := make([]*liveentity.OneToOneRoom, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if viewerCanSeeSeniorAnchor(viewerUserId, row.ID) {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

func filterOneToOneRowsByBlocked(rows []*liveentity.OneToOneRoom, userId uint64) []*liveentity.OneToOneRoom {
	if userId == 0 || len(rows) == 0 {
		return rows
	}
	blockedByAnchors := livefollowdao.GetBlockedByAnchorIDSet(userId)
	filtered := make([]*liveentity.OneToOneRoom, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if livefollowdao.IsBlocked(userId, row.ID) {
			continue
		}
		if _, hidden := blockedByAnchors[row.ID]; hidden {
			continue
		}
		filtered = append(filtered, row)
	}
	return filtered
}

func sortFilterOneToOneRows(ctx context.Context, rows []*liveentity.OneToOneRoom, statusFilter int) []*liveentity.OneToOneRoom {
	filtered := make([]*liveentity.OneToOneRoom, 0, len(rows))
	workStatusByAnchor := make(map[uint64]uint8, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		workStatus := oneToOneWorkStatusFromRow(row)
		switch statusFilter {
		case liveroomdto.OneToOneRoomStatusFilterWorking:
			if workStatus != anchorworkstatus.Working {
				continue
			}
		case liveroomdto.OneToOneRoomStatusFilterAnchorOffline:
			if workStatus != anchorworkstatus.Offline {
				continue
			}
		}
		workStatusByAnchor[row.ID] = workStatus
		filtered = append(filtered, row)
	}

	anchorIds := make([]uint64, 0, len(filtered))
	for _, row := range filtered {
		anchorIds = append(anchorIds, row.ID)
	}
	registerCountryByAnchor := loadAnchorRegisterCountryCodes(anchorIds)
	viewerCountry := requestCountryCodeFromContext(ctx)

	sort.SliceStable(filtered, func(i, j int) bool {
		wi := workStatusByAnchor[filtered[i].ID]
		wj := workStatusByAnchor[filtered[j].ID]
		if wi != wj {
			return wi > wj
		}
		if viewerCountry != "" {
			mi := registerCountryByAnchor[filtered[i].ID] == viewerCountry
			mj := registerCountryByAnchor[filtered[j].ID] == viewerCountry
			if mi != mj {
				return mi
			}
		}
		return false
	})
	return filtered
}

func loadAnchorRegisterCountryCodes(anchorIds []uint64) map[uint64]string {
	out := make(map[uint64]string, len(anchorIds))
	if len(anchorIds) == 0 {
		return out
	}
	locations := userloginlocationdao.GetByUserIds(anchorIds)
	for _, anchorId := range anchorIds {
		loc := locations[anchorId]
		if loc == nil {
			continue
		}
		if code := normalizeRegisterCountryCode(loc.RegisterCountry); code != "" {
			out[anchorId] = code
		}
	}
	return out
}

func normalizeRegisterCountryCode(raw string) string {
	code := ipgeo.NormalizeCountryCode(raw)
	if code == "" {
		return ""
	}
	if c, ok := country.Get(code); ok {
		return c.Code
	}
	return code
}

// requestCountryCodeFromContext 观众国家：优先请求头 CF-IPCountry（经 Cloudflare），否则客户端 IP Geo。
func requestCountryCodeFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}
	ip := strings.TrimSpace(r.GetClientIp())
	cfCountry := strings.TrimSpace(r.Header.Get("CF-IPCountry"))
	return ipgeo.ResolveCountryCode(ip, cfCountry)
}

func oneToOneListAnchorWorkStatus(anchorId uint64) uint8 {
	row := liveroomdao.FindOneToOneRoom(anchorId)
	if row == nil {
		row = liveroomdao.GetOneToOneRoomFromDB(anchorId)
	}
	if row == nil || !anchorworkstatus.IsValid(row.AnchorWorkStatus) {
		return anchorworkstatus.Offline
	}
	return row.AnchorWorkStatus
}

func buildOneToOneRoomListItems(ctx context.Context, rows []*liveentity.OneToOneRoom, userID uint64) []*liveroomdto.OneToOneRoomListItem {
	list := make([]*liveroomdto.OneToOneRoomListItem, 0, len(rows))
	for _, row := range rows {
		if item := toOneToOneRoomListItem(ctx, row, userID); item != nil {
			list = append(list, item)
		}
	}
	return list
}

// GetOneToOneRoomList App 分页查询1v1房间；工作态优先，同档按请求国家与主播注册国匹配优先排序。
func GetOneToOneRoomList(ctx context.Context, req *liveroomdto.GetOneToOneRoomListReq) (*liveroomdto.GetOneToOneRoomListRes, error) {
	if req == nil {
		req = &liveroomdto.GetOneToOneRoomListReq{}
	}
	res := listOneToOneRooms(ctx, req.Page, req.PageSize, req.StatusFilter, req.Key, false)
	pubOneToOneRoomListTracking(httpserver.GetAuthId(ctx), time.Now())
	return res, nil
}

// GetFollowedOneToOneRoomList App 分页查询当前用户关注主播的上架1v1房间；过滤与1v1列表相同，排序规则一致。
func GetFollowedOneToOneRoomList(ctx context.Context, req *liveroomdto.GetFollowedOneToOneRoomListReq) (*liveroomdto.GetOneToOneRoomListRes, error) {
	if req == nil {
		req = &liveroomdto.GetFollowedOneToOneRoomListReq{}
	}
	return listOneToOneRooms(ctx, req.Page, req.PageSize, req.StatusFilter, req.Key, true), nil
}

func listOneToOneRooms(ctx context.Context, page, pageSize, statusFilter int, key string, followedOnly bool) *liveroomdto.GetOneToOneRoomListRes {
	userID := httpserver.GetAuthId(ctx)
	page, pageSize = normalizeRoomListPage(page, pageSize)
	empty := &liveroomdto.GetOneToOneRoomListRes{
		Total:    0,
		Page:     page,
		PageSize: pageSize,
		List:     make([]*liveroomdto.OneToOneRoomListItem, 0),
	}
	if !livecfg.OneToOneLiveRoomEnabledFor(ctx) {
		return empty
	}

	cached := listOnShelfOneToOneRows()
	filtered := filterOneToOneRowsByKey(cached, key)
	if followedOnly {
		filtered = filterOneToOneRowsByFollowing(filtered, userID)
	}
	filtered = filterOneToOneRowsBySeniorAnchor(filtered, userID)
	filtered = applyOneToOneListRiskRows(ctx, filtered, userID)
	filtered = filterOneToOneRowsByBlocked(filtered, userID)
	filtered = sortFilterOneToOneRows(ctx, filtered, statusFilter)
	total := len(filtered)
	start, end := roomListPageRange(total, page, pageSize)
	return &liveroomdto.GetOneToOneRoomListRes{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     buildOneToOneRoomListItems(ctx, filtered[start:end], userID),
	}
}

type mergedRoomCandidate struct {
	room        *liveentity.LiveRoom
	inLive      bool
	inOneToOne  bool
	online      bool
	audienceCnt int
}

func collectMergedRoomCandidates(ctx context.Context, oneToOneEnabled bool) []*mergedRoomCandidate {
	liveRooms := filterRoomsForApp(ctx, getRoomListCache())
	byID := make(map[uint64]*mergedRoomCandidate, len(liveRooms))
	ordered := make([]*mergedRoomCandidate, 0, len(liveRooms))

	add := func(room *liveentity.LiveRoom, inLive, inOneToOne bool) {
		if room == nil {
			return
		}
		if cur, ok := byID[room.ID]; ok {
			if inLive {
				cur.inLive = true
			}
			if inOneToOne {
				cur.inOneToOne = true
			}
			return
		}
		c := &mergedRoomCandidate{
			room:        room,
			inLive:      inLive,
			inOneToOne:  inOneToOne,
			online:      push.IsOnline(room.ID),
			audienceCnt: appAudienceOnlineCount(room.ID, room.LiveRecordId),
		}
		byID[room.ID] = c
		ordered = append(ordered, c)
	}

	for _, room := range liveRooms {
		add(room, true, false)
	}
	if oneToOneEnabled {
		for _, room := range listOnShelfOneToOneLiveRooms() {
			add(room, false, true)
		}
	}
	return ordered
}

func filterMergedRoomCandidatesByOnline(cands []*mergedRoomCandidate, onlineStatusFilter int) []*mergedRoomCandidate {
	if onlineStatusFilter == 0 {
		return cands
	}
	out := make([]*mergedRoomCandidate, 0, len(cands))
	for _, c := range cands {
		if c == nil || c.room == nil {
			continue
		}
		switch onlineStatusFilter {
		case liveroomdto.OneToOneRoomWsOnlineStatusOnline:
			if !c.online {
				continue
			}
		case liveroomdto.OneToOneRoomWsOnlineStatusOffline:
			if c.online {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

func sortMergedRoomCandidates(cands []*mergedRoomCandidate) {
	onlineCounts := make(map[uint64]int, len(cands))
	for _, c := range cands {
		if c == nil || c.room == nil {
			continue
		}
		onlineCounts[c.room.ID] = c.audienceCnt
	}
	// 开播优先;开播档内不比 WS 在线;未开播再按 WS 在线优先;其余沿用房间列表相对序规则
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a == nil || a.room == nil {
			return false
		}
		if b == nil || b.room == nil {
			return true
		}
		liveA := a.room.LiveRecordId > 0
		liveB := b.room.LiveRecordId > 0
		if liveA != liveB {
			return liveA
		}
		if liveA {
			return false
		}
		if a.online != b.online {
			return a.online
		}
		return compareLiveRoomsForList(a.room, b.room, onlineCounts)
	})
}

func buildMergedRoomListItems(ctx context.Context, cands []*mergedRoomCandidate, userID uint64, oneToOneEnabled bool) []*liveroomdto.MergedRoomListItem {
	list := make([]*liveroomdto.MergedRoomListItem, 0, len(cands))
	for _, c := range cands {
		if c == nil || c.room == nil {
			continue
		}
		item := &liveroomdto.MergedRoomListItem{}
		if c.inLive {
			item.LiveRoom = toLiveRoomListItem(ctx, c.room, userID)
		}
		if oneToOneEnabled && c.inOneToOne {
			base := toLiveRoomListItem(ctx, c.room, userID)
			if base != nil {
				one := &liveroomdto.OneToOneRoomListItem{
					LiveRoomListItem: *base,
					OnlineStatus:     oneToOneListAnchorWorkStatus(c.room.ID),
				}
				if row := liveroomdao.GetOneToOneRoom(c.room.ID); row != nil {
					overlayOneToOneListItem(&one.LiveRoomListItem, row)
					one.CallCount = row.CallCount
					if anchorworkstatus.IsValid(row.AnchorWorkStatus) {
						one.OnlineStatus = row.AnchorWorkStatus
					}
				}
				item.OneToOneRoom = one
			}
		}
		list = append(list, item)
	}
	return list
}

// GetMergedRoomList App 合并上架直播间与上架1v1；排序开播优先，未开播再按 WS 在线优先。
func GetMergedRoomList(ctx context.Context, req *liveroomdto.GetMergedRoomListReq) (*liveroomdto.GetMergedRoomListRes, error) {
	userID := httpserver.GetAuthId(ctx)
	page, pageSize := normalizeRoomListPage(req.Page, req.PageSize)
	oneToOneEnabled := livecfg.OneToOneLiveRoomEnabledFor(ctx)

	cands := collectMergedRoomCandidates(ctx, oneToOneEnabled)
	rooms := make([]*liveentity.LiveRoom, 0, len(cands))
	candByID := make(map[uint64]*mergedRoomCandidate, len(cands))
	for _, c := range cands {
		if c == nil || c.room == nil {
			continue
		}
		rooms = append(rooms, c.room)
		candByID[c.room.ID] = c
	}

	tagId := req.TagId
	switch resolveSpecialRoomTagFilterMode(tagId) {
	case specialRoomTagNameAll:
		tagId = 0
	case specialRoomTagNameMy:
		rooms = filterRoomsByFollowing(rooms, userID)
		tagId = 0
	}
	rooms = filterRoomsByStatus(rooms, req.StatusFilter)
	rooms = filterRoomsByQuery(rooms, tagId, req.Title, req.Notice, req.Key)
	rooms = filterRoomsBySeniorAnchor(rooms, userID)
	rooms = filterRoomsByBlocked(rooms, userID)

	filtered := make([]*mergedRoomCandidate, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if c := candByID[room.ID]; c != nil {
			filtered = append(filtered, c)
		}
	}
	filtered = filterMergedRoomCandidatesByOnline(filtered, req.OnlineStatusFilter)
	sortMergedRoomCandidates(filtered)

	total := len(filtered)
	start, end := roomListPageRange(total, page, pageSize)
	return &liveroomdto.GetMergedRoomListRes{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     buildMergedRoomListItems(ctx, filtered[start:end], userID, oneToOneEnabled),
	}, nil
}

// GetFollowedRoomList App 分页查询当前用户关注的直播间(按关注时间倒序)
func GetFollowedRoomList(ctx context.Context, req *liveroomdto.GetFollowedLiveRoomListReq) (*liveroomdto.GetLiveRoomListRes, error) {
	userId := httpserver.GetAuthId(ctx)
	page, pageSize := normalizeRoomListPage(req.Page, req.PageSize)

	followingTotal := userinfodao.GetFollowCount(userId)
	followings := livefollowdao.GetFollowingsByUser(userId, 1, followingTotal)
	rooms := make([]*liveentity.LiveRoom, 0, len(followings))
	for _, f := range followings {
		if f == nil {
			continue
		}
		room := liveroomdao.GetRoomById(f.AnchorId)
		if room == nil || IsRoomBanned(room) || IsRoomOffShelf(room) || isDisabledBotAnchorRoom(room) {
			continue
		}
		if !isRoomVisibleInAppRoomList(ctx, room) {
			continue
		}
		rooms = append(rooms, room)
	}

	filtered := filterRoomsByStatus(rooms, req.StatusFilter)
	filtered = filterRoomsByKey(filtered, req.Key)
	filtered = filterRoomsBySeniorAnchor(filtered, userId)
	filtered = filterRoomsByBlocked(filtered, userId)
	total := len(filtered)
	start, end := roomListPageRange(total, page, pageSize)

	list := buildLiveRoomListItems(ctx, filtered[start:end], userId)
	if len(list) == 0 {
		list = make([]*liveroomdto.LiveRoomListItem, 0)
	}

	return &liveroomdto.GetLiveRoomListRes{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     list,
	}, nil
}

func normalizeNearbyLiveRoomCount(count int) int {
	if count <= 0 {
		return nearbyLiveRoomDefaultCount
	}
	if count > nearbyLiveRoomMaxCount {
		return nearbyLiveRoomMaxCount
	}
	return count
}

func findLiveRoomIndex(rooms []*liveentity.LiveRoom, roomId uint64) int {
	for i, room := range rooms {
		if room != nil && room.ID == roomId {
			return i
		}
	}
	return -1
}

func collectNearbyLiveRooms(rooms []*liveentity.LiveRoom, currentIdx, direction, count int) []*liveentity.LiveRoom {
	if currentIdx < 0 || len(rooms) == 0 || count <= 0 {
		return make([]*liveentity.LiveRoom, 0)
	}
	result := make([]*liveentity.LiveRoom, 0, count)
	switch direction {
	case liveroomdto.NearbyLiveRoomDirectionDown:
		for i := currentIdx + 1; i < len(rooms) && len(result) < count; i++ {
			result = append(result, rooms[i])
		}
	case liveroomdto.NearbyLiveRoomDirectionUp:
		for i := currentIdx - 1; i >= 0 && len(result) < count; i-- {
			result = append(result, rooms[i])
		}
	}
	return result
}

func liveRoomCategoryFromCache(room *liveentity.LiveRoom) uint8 {
	if room == nil {
		return liveentity.LiveRoomCategoryHot
	}
	cfg := liveroomdao.GetLiveRoomCfgFromCache(room.ID)
	if cfg == nil {
		if room.Status == liveentity.LiveRoomStatusOnShelf {
			cfg = liveroomdao.GetLiveRoomCfg(room.ID)
		} else {
			cfg = liveroomdao.GetLiveRoomCfgForCMS(room.ID)
		}
	}
	if cfg == nil {
		return liveentity.LiveRoomCategoryHot
	}
	return normalizeLiveRoomCategory(cfg.Category)
}

// liveRoomCategoryAppEntryEnabled 与 /sysInfo/cfg 四类 App 入口开关一致；关闭的类型不在 App 房间列表展示。
func liveRoomCategoryAppEntryEnabled(ctx context.Context, category uint8) bool {
	switch normalizeLiveRoomCategory(category) {
	case liveentity.LiveRoomCategoryHot:
		return livecfg.ShowcaseLiveRoomEnabledFor(ctx)
	case liveentity.LiveRoomCategoryGame:
		return livecfg.GameLiveRoomEnabledFor(ctx)
	case liveentity.LiveRoomCategoryVoiceChat:
		return livecfg.VoiceChatLiveRoomEnabledFor(ctx)
	default:
		return true
	}
}

func isRoomVisibleInAppRoomList(ctx context.Context, room *liveentity.LiveRoom) bool {
	if room == nil {
		return false
	}
	return liveRoomCategoryAppEntryEnabled(ctx, liveRoomCategoryFromCache(room))
}

func filterRoomsByCategory(rooms []*liveentity.LiveRoom, category uint8) []*liveentity.LiveRoom {
	if len(rooms) == 0 {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		if liveRoomCategoryFromCache(room) == category {
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func buildHotLiveRoomListItems(ctx context.Context, rooms []*liveentity.LiveRoom, userId uint64, startRank int) []*liveroomdto.HotLiveRoomListItem {
	list := make([]*liveroomdto.HotLiveRoomListItem, 0, len(rooms))
	rank := startRank
	for _, room := range rooms {
		if room == nil {
			continue
		}
		list = append(list, &liveroomdto.HotLiveRoomListItem{
			LiveRoomListItem: *toLiveRoomListItem(ctx, room, userId),
			Rank:             rank,
		})
		rank++
	}
	return list
}

func getCategoryLiveRoomList(ctx context.Context, pageIndex, pageSize int, category uint8, liveOnly bool, key string) (*liveroomdto.GetHotLiveRoomListRes, error) {
	userId := httpserver.GetAuthId(ctx)
	if !liveRoomCategoryAppEntryEnabled(ctx, category) {
		return &liveroomdto.GetHotLiveRoomListRes{
			Total:     0,
			PageIndex: pageIndex,
			PageSize:  pageSize,
			List:      make([]*liveroomdto.HotLiveRoomListItem, 0),
		}, nil
	}

	cached := filterRoomsForApp(ctx, getRoomListCache())
	if cached == nil {
		return &liveroomdto.GetHotLiveRoomListRes{
			Total:     0,
			PageIndex: pageIndex,
			PageSize:  pageSize,
			List:      make([]*liveroomdto.HotLiveRoomListItem, 0),
		}, nil
	}

	filtered := filterRoomsByCategory(cached, category)
	if liveOnly {
		filtered = filterRoomsByStatus(filtered, int(userstatus.LiveRoomStatusLive))
	}
	filtered = filterRoomsByKey(filtered, key)
	filtered = filterRoomsBySeniorAnchor(filtered, userId)
	filtered = filterRoomsByBlocked(filtered, userId)
	total := len(filtered)
	start, end := roomListPageRange(total, pageIndex, pageSize)
	list := buildHotLiveRoomListItems(ctx, filtered[start:end], userId, start+1)
	if len(list) == 0 {
		list = make([]*liveroomdto.HotLiveRoomListItem, 0)
	}

	return &liveroomdto.GetHotLiveRoomListRes{
		Total:     total,
		PageIndex: pageIndex,
		PageSize:  pageSize,
		List:      list,
	}, nil
}

// GetHotLiveRoomList App 分页查询全部上架直播间(不按房间类型过滤;缓存已按开播优先排序,含排名)
func GetHotLiveRoomList(ctx context.Context, req *liveroomdto.GetHotLiveRoomListReq) (*liveroomdto.GetHotLiveRoomListRes, error) {
	pageIndex, pageSize := normalizeRoomListPage(req.PageIndex, req.PageSize)
	userId := httpserver.GetAuthId(ctx)

	cached := filterRoomsForApp(ctx, getRoomListCache())
	if cached == nil {
		return &liveroomdto.GetHotLiveRoomListRes{
			Total:     0,
			PageIndex: pageIndex,
			PageSize:  pageSize,
			List:      make([]*liveroomdto.HotLiveRoomListItem, 0),
		}, nil
	}

	filtered := filterRoomsByKey(cached, req.Key)
	filtered = filterRoomsBySeniorAnchor(filtered, userId)
	filtered = filterRoomsByBlocked(filtered, userId)
	total := len(filtered)
	start, end := roomListPageRange(total, pageIndex, pageSize)
	list := buildHotLiveRoomListItems(ctx, filtered[start:end], userId, start+1)
	if len(list) == 0 {
		list = make([]*liveroomdto.HotLiveRoomListItem, 0)
	}

	return &liveroomdto.GetHotLiveRoomListRes{
		Total:     total,
		PageIndex: pageIndex,
		PageSize:  pageSize,
		List:      list,
	}, nil
}

// GetVoiceChatLiveRoomList App 分页查询语聊房分类列表(走内存缓存排序,含排名)
func GetVoiceChatLiveRoomList(ctx context.Context, req *liveroomdto.GetVoiceChatLiveRoomListReq) (*liveroomdto.GetVoiceChatLiveRoomListRes, error) {
	pageIndex, pageSize := normalizeRoomListPage(req.PageIndex, req.PageSize)
	return getCategoryLiveRoomList(ctx, pageIndex, pageSize, liveentity.LiveRoomCategoryVoiceChat, false, req.Key)
}

// GetNearbyLiveRoomList App 以当前直播间为锚点,获取列表中相邻的直播中直播间(走内存缓存排序)
func GetNearbyLiveRoomList(ctx context.Context, req *liveroomdto.GetNearbyLiveRoomListReq) (*liveroomdto.GetNearbyLiveRoomListRes, error) {
	userId := httpserver.GetAuthId(ctx)
	count := normalizeNearbyLiveRoomCount(req.Count)

	cached := filterRoomsForApp(ctx, getRoomListCache())
	if cached == nil {
		return &liveroomdto.GetNearbyLiveRoomListRes{
			List: make([]*liveroomdto.LiveRoomListItem, 0),
		}, nil
	}

	liveRooms := filterRoomsByStatus(cached, int(userstatus.LiveRoomStatusLive))
	liveRooms = filterRoomsBySeniorAnchor(liveRooms, userId)
	liveRooms = filterRoomsByBlocked(liveRooms, userId)
	currentIdx := findLiveRoomIndex(liveRooms, req.RoomId)
	nearbyRooms := collectNearbyLiveRooms(liveRooms, currentIdx, req.Direction, count)

	list := buildLiveRoomListItems(ctx, nearbyRooms, userId)
	if len(list) == 0 {
		list = make([]*liveroomdto.LiveRoomListItem, 0)
	}
	return &liveroomdto.GetNearbyLiveRoomListRes{List: list}, nil
}
