package liveroomdto

import "github.com/gogf/gf/v2/frame/g"

// GetLiveRoomListReq App 分页查询直播间列表
type GetLiveRoomListReq struct {
	g.Meta       `path:"/roomList" method:"post" summary:"查询直播间列表" tags:"直播间"`
	Page         int    `json:"page" dc:"页码(从1开始,默认1)"`
	PageSize     int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	StatusFilter int    `json:"statusFilter" dc:"状态过滤(0=全部,1=仅直播中,2=仅未开播/已下播)"`
	TagId        uint64 `json:"tagId,string" dc:"标签ID(0=全部)"`
	Title        string `json:"title" dc:"标题(模糊匹配)"`
	Notice       string `json:"notice" dc:"公告(模糊匹配)"`
	Key          string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

// LiveRoomListItem 直播间列表条目
type LiveRoomListItem struct {
	RoomId                string  `json:"roomId" dc:"直播间ID(同主播用户ID)"`
	GuildId               string  `json:"guildId" dc:"所属工会ID"`
	Title                 string  `json:"title" dc:"直播间标题"`
	Cover                 string  `json:"cover" dc:"封面图URL(已拼资源域名)"`
	Notice                string  `json:"notice" dc:"公告"`
	Status                uint8   `json:"status" dc:"状态(0未开播,1直播中)"`
	Category              uint8   `json:"category" dc:"分类(1=hot,2=game,5=语聊房)"`
	VoiceChatMicSeatCount uint8   `json:"voiceChatMicSeatCount" dc:"语聊麦位总数(含主播位;非语聊房为0)"`
	TagId                 string  `json:"tagId" dc:"直播间标签ID"`
	TagName               string  `json:"tagName" dc:"直播间标签名称"`
	Billing               float64 `json:"billing" dc:"视频通话价格(每分钟钻石)"`
	AllowCallIcon         bool    `json:"allowCallIcon" dc:"1v1通话按钮;CMS oneToOneLiveRoomEnabled且主播one_to_one_rooms上架"`
	CreateAt              int64   `json:"createAt" dc:"创建时间(秒)"`
	AnchorNickname        string  `json:"anchorNickname" dc:"主播昵称"`
	AnchorAvatar          string  `json:"anchorAvatar" dc:"主播头像URL(已拼资源域名)"`
	OnlineCount           int     `json:"onlineCount" dc:"在线观众人数(不含主播)"`
	AgoraToken            string  `json:"agoraToken" dc:"声网RTC Token"`
	AgoraTokenExpireAt    int64   `json:"agoraTokenExpireAt" dc:"声网Token过期时间(Unix秒)"`
	IsBotAnchor           bool    `json:"isBotAnchor" dc:"是否机器人主播"`
	IsTest                bool    `json:"isTest" dc:"是否测试机器人主播"`
	CloudPlayerVideo      string  `json:"cloudPlayerVideo" dc:"云播视频地址"`
	UserType              uint8   `json:"userType" dc:"主播用户类型(7=高级主播)"`
}

type GetLiveRoomListRes struct {
	Total    int                 `json:"total" dc:"总条数"`
	Page     int                 `json:"page" dc:"当前页码"`
	PageSize int                 `json:"pageSize" dc:"每页数量"`
	List     []*LiveRoomListItem `json:"list" dc:"直播间列表"`
}

const (
	OneToOneRoomStatusFilterAll            = 0
	OneToOneRoomStatusFilterWorking        = 1 // statusFilter: 仅 anchor_work_status=工作
	OneToOneRoomStatusFilterAnchorOffline  = 2 // statusFilter: 仅 anchor_work_status=离线
	OneToOneRoomWsOnlineStatusOnline  = 1 // mergedRoomList.onlineStatusFilter: WebSocket 在线
	OneToOneRoomWsOnlineStatusOffline = 2 // mergedRoomList.onlineStatusFilter: WebSocket 离线
)

// GetOneToOneRoomListReq App 分页查询1v1房间列表；statusFilter 按 one_to_one_rooms.anchor_work_status 过滤。
type GetOneToOneRoomListReq struct {
	g.Meta       `path:"/oneToOneRoomList" method:"post" summary:"查询1v1房间列表" tags:"直播间"`
	Page         int    `json:"page" dc:"页码(从1开始,默认1)"`
	PageSize     int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	StatusFilter int    `json:"statusFilter" v:"in:0,1,2#工作状态无效" dc:"主播工作状态过滤(0=全部,1=工作,2=离线;对齐anchor_work_status)"`
	Key          string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

// OneToOneRoomListItem 1v1房间列表条目。
type OneToOneRoomListItem struct {
	LiveRoomListItem
	OnlineStatus uint8  `json:"onlineStatus" dc:"主播工作状态(0=离线,1=工作;对齐one_to_one_rooms.anchor_work_status)"`
	CallCount    uint64 `json:"callCount" dc:"累计1v1视频通话接通次数"`
}

type GetOneToOneRoomListRes struct {
	Total    int                     `json:"total" dc:"总条数"`
	Page     int                     `json:"page" dc:"当前页码"`
	PageSize int                     `json:"pageSize" dc:"每页数量"`
	List     []*OneToOneRoomListItem `json:"list" dc:"1v1房间列表(工作态优先;同档按观众请求国家与主播注册国匹配优先)"`
}

// GetFollowedOneToOneRoomListReq App 分页查询当前用户关注主播的1v1房间。
type GetFollowedOneToOneRoomListReq struct {
	g.Meta       `path:"/followedOneToOneRoomList" method:"post" summary:"查询我关注的主播1v1房间列表" tags:"直播间"`
	Page         int    `json:"page" dc:"页码(从1开始,默认1)"`
	PageSize     int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	StatusFilter int    `json:"statusFilter" v:"in:0,1,2#工作状态无效" dc:"主播工作状态过滤(0=全部,1=工作,2=离线;对齐anchor_work_status)"`
	Key          string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

// GetMergedRoomListReq App 合并直播间与1v1房间列表(并集)；过滤参数对齐 roomList + oneToOneRoomList。
type GetMergedRoomListReq struct {
	g.Meta             `path:"/mergedRoomList" method:"post" summary:"合并直播间与1v1房间列表" tags:"直播间"`
	Page               int    `json:"page" dc:"页码(从1开始,默认1)"`
	PageSize           int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	StatusFilter       int    `json:"statusFilter" dc:"开播状态过滤(0=全部,1=仅开播,2=仅未开播;对齐roomList)"`
	OnlineStatusFilter int    `json:"onlineStatusFilter" v:"in:0,1,2#在线状态无效" dc:"WebSocket在线过滤(0=全部,1=在线,2=离线;仅合并列表)"`
	TagId              uint64 `json:"tagId,string" dc:"标签ID(0=全部;对齐roomList)"`
	Title              string `json:"title" dc:"标题(模糊匹配;对齐roomList)"`
	Notice             string `json:"notice" dc:"公告(模糊匹配;对齐roomList)"`
	Key                string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

// MergedRoomListItem 合并列表条目；未开通/未上架或CMS关闭1v1时 oneToOneRoom 为 null；仅1v1上架时 liveRoom 可为 null。
type MergedRoomListItem struct {
	LiveRoom     *LiveRoomListItem     `json:"liveRoom" dc:"直播间条目(等同roomList单条;未上架直播间时为null)"`
	OneToOneRoom *OneToOneRoomListItem `json:"oneToOneRoom" dc:"1v1条目(等同oneToOneRoomList单条;未开通/CMS关闭时为null)"`
}

type GetMergedRoomListRes struct {
	Total    int                   `json:"total" dc:"总条数"`
	Page     int                   `json:"page" dc:"当前页码"`
	PageSize int                   `json:"pageSize" dc:"每页数量"`
	List     []*MergedRoomListItem `json:"list" dc:"合并列表(开播优先,未开播再按WS在线优先)"`
}

// GetFollowedLiveRoomListReq App 分页查询当前用户关注的直播间列表
type GetFollowedLiveRoomListReq struct {
	g.Meta       `path:"/followedRoomList" method:"post" summary:"查询我关注的直播间列表" tags:"直播间"`
	Page         int    `json:"page" dc:"页码(从1开始,默认1)"`
	PageSize     int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	StatusFilter int    `json:"statusFilter" dc:"状态过滤(0=全部,1=仅直播中,2=仅未开播/已下播)"`
	Key          string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

const (
	NearbyLiveRoomDirectionDown = 1 // 往下列表序号更大的直播间(在线人数更少)
	NearbyLiveRoomDirectionUp   = 2 // 往下列表序号更小的直播间(在线人数更多)
)

// GetNearbyLiveRoomListReq App 以当前直播间为锚点,按列表顺序获取相邻的直播中直播间
type GetNearbyLiveRoomListReq struct {
	g.Meta    `path:"/nearbyRoomList" method:"post" summary:"查询相邻直播间列表" tags:"直播间"`
	RoomId    uint64 `json:"roomId,string" v:"required#直播间ID不能为空" dc:"当前直播间ID"`
	Direction int    `json:"direction" v:"required|in:1,2#方向不能为空|方向无效" dc:"方向(1=往下,2=往上)"`
	Count     int    `json:"count" dc:"获取数量(默认1,最大20)"`
}

type GetNearbyLiveRoomListRes struct {
	List []*LiveRoomListItem `json:"list" dc:"相邻直播间列表(不含当前房间,仅直播中)"`
}

// GetHotLiveRoomListReq App 分页查询全部上架直播间(开播优先,不按房间类型过滤)
type GetHotLiveRoomListReq struct {
	g.Meta    `path:"/hotRoomList" method:"post" summary:"查询上架直播间列表(开播优先,不按类型过滤)" tags:"直播间"`
	PageIndex int    `json:"pageIndex" dc:"页码(从1开始,默认1)"`
	PageSize  int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	Key       string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

// HotLiveRoomListItem Hot 直播间列表条目(含排名)
type HotLiveRoomListItem struct {
	LiveRoomListItem
	Rank int `json:"rank" dc:"排名(基于列表缓存排序,从1开始)"`
}

type GetHotLiveRoomListRes struct {
	Total     int                    `json:"total" dc:"总条数"`
	PageIndex int                    `json:"pageIndex" dc:"当前页码"`
	PageSize  int                    `json:"pageSize" dc:"每页数量"`
	List      []*HotLiveRoomListItem `json:"list" dc:"上架直播间列表(开播优先)"`
}

// GetVoiceChatLiveRoomListReq App 分页查询语聊房分类直播间列表(走内存缓存排序,含排名)
type GetVoiceChatLiveRoomListReq struct {
	g.Meta    `path:"/voiceChatRoomList" method:"post" summary:"查询语聊房直播间列表" tags:"直播间"`
	PageIndex int    `json:"pageIndex" dc:"页码(从1开始,默认1)"`
	PageSize  int    `json:"pageSize" dc:"每页数量(默认20,最大100)"`
	Key       string `json:"key" dc:"关键字(模糊匹配主播ID或主播昵称)"`
}

type GetVoiceChatLiveRoomListRes = GetHotLiveRoomListRes
