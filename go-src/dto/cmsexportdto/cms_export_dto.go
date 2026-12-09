package cmsexportdto

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	ExportTypeLiveRecord                       = "liveRecord"
	ExportTypeLiveRevenueLog                   = "liveRevenueLog"
	ExportTypeVideoCallLog                     = "videoCallLog"
	ExportTypeAnchorIncomeSettlementLog        = "anchorIncomeSettlementLog"
	ExportTypeGuildIncomeSettlementLog         = "guildIncomeSettlementLog"
	ExportTypeGuildAnchorIncomeSettlementLog   = "guildAnchorIncomeSettlementLog"
	ExportTypeMyGuildAnchorIncomeSettlementLog = "myGuildAnchorIncomeSettlementLog"
	ExportTypeAnchorDailyEffectiveLive         = "anchorDailyEffectiveLive"
	ExportTypeGuildDailyEffectiveLive          = "guildDailyEffectiveLive"
	ExportTypeGuildAnchorDailyEffectiveLive    = "guildAnchorDailyEffectiveLive"
	ExportTypeMyGuildAnchorDailyEffectiveLive  = "myGuildAnchorDailyEffectiveLive"
	ExportTypeLiveDailyEffectiveLive           = "liveDailyEffectiveLive"
	ExportTypeLiveDailyEffectiveLiveByGuild    = "liveDailyEffectiveLiveByGuild"
	ExportTypeLiveWeeklyUnsettledLive          = "liveWeeklyUnsettledLive"
	ExportTypeCurrencyLog                      = "currencyLog"
	ExportTypeGameBetLog                       = "gameBetLog"
	ExportTypeGameWinLog                       = "gameWinLog"
	ExportTypeShortVideoAuthorSettlementLog    = "shortVideoAuthorSettlementLog"
	ExportTypeRechargeOrder                    = "rechargeOrder"
	ExportTypeUserList                         = "userList"
)

type CMSExportResult struct {
	ExportId  string `json:"exportId"`
	FileName  string `json:"fileName"`
	FileUrl   string `json:"fileUrl"`
	Total     int    `json:"total"`
	PageIndex int    `json:"pageIndex"`
	PageSize  int    `json:"pageSize"`
}

type CMSExportJobProgress struct {
	ExportedRows int `json:"exportedRows"`
	TotalRows    int `json:"totalRows"`
}

type CMSSubmitExportJobReq struct {
	g.Meta     `path:"/submitJob" method:"post" summary:"CMS提交异步导出任务" tags:"CMS导出"`
	ExportType string          `json:"exportType" v:"required#导出类型不能为空"`
	Payload    json.RawMessage `json:"payload" v:"required#导出参数不能为空"`
}

type CMSSubmitExportJobRes struct {
	JobId         string `json:"jobId"`
	QueuePosition int    `json:"queuePosition"`
}

type CMSGetExportJobReq struct {
	g.Meta `path:"/getJob" method:"post" summary:"CMS获取异步导出任务状态" tags:"CMS导出"`
	JobId  string `json:"jobId" v:"required#任务ID不能为空"`
}

type CMSGetExportJobRes struct {
	JobId         string                `json:"jobId"`
	ExportType    string                `json:"exportType"`
	Status        string                `json:"status"`
	QueuePosition int                   `json:"queuePosition"`
	ErrorMessage  string                `json:"errorMessage"`
	Progress      *CMSExportJobProgress `json:"progress"`
	Result        any                   `json:"result"`
}

type CMSDeleteExportReq struct {
	g.Meta   `path:"/deleteExport" method:"post" summary:"CMS删除导出文件" tags:"CMS导出"`
	ExportId string `json:"exportId" v:"required#导出ID不能为空"`
}

type CMSDeleteExportRes struct {
	Success bool `json:"success"`
}

type CMSExportHeadersPayload struct {
	Headers []string `json:"headers" v:"required#表头不能为空"`
}

type CMSExportLiveRecordPayload struct {
	CMSExportHeadersPayload
	AnchorId         string   `json:"anchorId"`
	PlatformAnchorId string   `json:"platformAnchorId"`
	GuildAnchorId    string   `json:"guildAnchorId"`
	AnchorIds        []string `json:"anchorIds"`
	LiveRecordId     string   `json:"liveRecordId"`
	Keyword          string   `json:"keyword"`
	StartTime        int64    `json:"startTime"`
	EndTime          int64    `json:"endTime"`
}

type CMSExportLiveRevenueLogPayload struct {
	CMSExportHeadersPayload
	ReceiverId       string   `json:"receiverId"`
	PlatformAnchorId string   `json:"platformAnchorId"`
	GuildAnchorId    string   `json:"guildAnchorId"`
	ReceiverIds      []string `json:"receiverIds"`
	LiveRecordId     string   `json:"liveRecordId"`
	Keyword          string   `json:"keyword"`
	RevenueType      uint8    `json:"revenueType"`
	StartTime        int64    `json:"startTime"`
	EndTime          int64    `json:"endTime"`
}

type CMSExportVideoCallLogPayload struct {
	CMSExportHeadersPayload
	CallerId         string   `json:"callerId"`
	ReceiverId       string   `json:"receiverId"`
	Keyword          string   `json:"keyword"`
	CostFilter       uint8    `json:"costFilter"`
	PlatformAnchorId string   `json:"platformAnchorId"`
	GuildAnchorId    string   `json:"guildAnchorId"`
	ReceiverIds      []string `json:"receiverIds"`
	PartyId          string   `json:"partyId"`
	Source           uint8    `json:"source"`
	Status           uint8    `json:"status"`
	StartTime        int64    `json:"startTime"`
	EndTime          int64    `json:"endTime"`
}

type CMSExportAnchorIncomeSettlementLogPayload struct {
	CMSExportHeadersPayload
	RoomId                    string   `json:"roomId"`
	AnchorIds                 []string `json:"anchorIds"`
	StartTime                 int64    `json:"startTime"`
	EndTime                   int64    `json:"endTime"`
	TransferStartTime         int64    `json:"transferStartTime"`
	TransferEndTime           int64    `json:"transferEndTime"`
	PayoutOnly                bool     `json:"payoutOnly"`
	HideHistoricalTransferred bool     `json:"hideHistoricalTransferred"`
	Status                    *uint8   `json:"status"`
	DirectPayout              *bool    `json:"directPayout"`
	OrderByReceivableUsdDesc  bool     `json:"orderByReceivableUsdDesc"`
	IncludePayoutInfo         bool     `json:"includePayoutInfo"`
}

type CMSExportGuildIncomeSettlementLogPayload struct {
	CMSExportHeadersPayload
	GuildId               string `json:"guildId"`
	StartTime             int64  `json:"startTime"`
	EndTime               int64  `json:"endTime"`
	NormalGuildOnly       bool   `json:"normalGuildOnly"`
	CoinMerchantGuildOnly bool   `json:"coinMerchantGuildOnly"`
}

type CMSExportGuildAnchorIncomeSettlementLogPayload struct {
	CMSExportHeadersPayload
	GuildId   string `json:"guildId"`
	RoomId    string `json:"roomId"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
}

type CMSExportMyGuildAnchorIncomeSettlementLogPayload struct {
	CMSExportHeadersPayload
	GuildId   string `json:"guildId"`
	RoomId    string `json:"roomId"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
}

type CMSExportDailyEffectiveLiveLabels struct {
	SettledYesText string `json:"settledYesText"`
	SettledNoText  string `json:"settledNoText"`
}

type CMSExportAnchorDailyEffectiveLivePayload struct {
	CMSExportHeadersPayload
	CMSExportDailyEffectiveLiveLabels
	AnchorId      uint64 `json:"anchorId"`
	LiveDateStart string `json:"liveDateStart"`
	LiveDateEnd   string `json:"liveDateEnd"`
	Settled       int8   `json:"settled"`
}

type CMSExportGuildDailyEffectiveLivePayload struct {
	CMSExportHeadersPayload
	CMSExportDailyEffectiveLiveLabels
	GuildId       uint64 `json:"guildId"`
	LiveDateStart string `json:"liveDateStart"`
	LiveDateEnd   string `json:"liveDateEnd"`
	Settled       int8   `json:"settled"`
}

type CMSExportGuildAnchorDailyEffectiveLivePayload struct {
	CMSExportHeadersPayload
	CMSExportDailyEffectiveLiveLabels
	GuildId       string `json:"guildId"`
	RoomId        string `json:"roomId"`
	LiveDateStart string `json:"liveDateStart"`
	LiveDateEnd   string `json:"liveDateEnd"`
	Settled       int8   `json:"settled"`
}

type CMSExportMyGuildAnchorDailyEffectiveLivePayload struct {
	CMSExportHeadersPayload
	CMSExportDailyEffectiveLiveLabels
	RoomId        string   `json:"roomId"`
	RoomIds       []string `json:"roomIds"`
	LiveDateStart string   `json:"liveDateStart"`
	LiveDateEnd   string   `json:"liveDateEnd"`
	Settled       int8     `json:"settled"`
}

type CMSExportLiveDailyEffectiveLivePayload struct {
	CMSExportHeadersPayload
	CMSExportDailyEffectiveLiveLabels
	AnchorId         string   `json:"anchorId"`
	PlatformAnchorId string   `json:"platformAnchorId"`
	GuildAnchorId    string   `json:"guildAnchorId"`
	AnchorIds        []string `json:"anchorIds"`
	LiveDateStart    string   `json:"liveDateStart"`
	LiveDateEnd      string   `json:"liveDateEnd"`
	Keyword          string   `json:"keyword"`
	Settled          int8     `json:"settled"`
}

// CMSExportLiveDailyEffectiveLiveByGuildPayload 按勾选工会分别导出(一个工会一个CSV,打包ZIP)
type CMSExportLiveDailyEffectiveLiveByGuildPayload struct {
	CMSExportHeadersPayload
	CMSExportDailyEffectiveLiveLabels
	GuildIds      []string `json:"guildIds" dc:"勾选的工会ID列表"`
	LiveDateStart string   `json:"liveDateStart"`
	LiveDateEnd   string   `json:"liveDateEnd"`
	Keyword       string   `json:"keyword"`
	Settled       int8     `json:"settled"`
}

type CMSExportLiveWeeklyUnsettledLivePayload struct {
	CMSExportHeadersPayload
	AnchorId         string   `json:"anchorId"`
	PlatformAnchorId string   `json:"platformAnchorId"`
	GuildAnchorId    string   `json:"guildAnchorId"`
	AnchorIds        []string `json:"anchorIds"`
	Keyword          string   `json:"keyword"`
}

type CMSExportCurrencyLogPayload struct {
	CMSExportHeadersPayload
	UserId       string `json:"userId"`
	CurrencyType uint8  `json:"currencyType"`
	StartTime    int64  `json:"startTime"`
	EndTime      int64  `json:"endTime"`
	Lang         string `json:"lang" dc:"导出文案语言(如zh-CN/en/id);空则默认英文"`
}

type CMSExportGameBetLogPayload struct {
	CMSExportHeadersPayload
	UserId       string   `json:"userId"`
	GameCode     string   `json:"gameCode"`
	GameCodes    []string `json:"gameCodes"`
	OrderId      string   `json:"orderId"`
	PlatformType string   `json:"platformType"`
}

type CMSExportGameWinLogPayload struct {
	CMSExportHeadersPayload
	UserId       string   `json:"userId"`
	GameCode     string   `json:"gameCode"`
	GameCodes    []string `json:"gameCodes"`
	OrderId      string   `json:"orderId"`
	PlatformType string   `json:"platformType"`
}

type CMSExportShortVideoAuthorSettlementLogPayload struct {
	CMSExportHeadersPayload
	UserId    string `json:"userId"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
}

type CMSExportRechargeOrderPayload struct {
	CMSExportHeadersPayload
	OrderId      string            `json:"orderId"`
	UserId       string            `json:"userId"`
	StatusFilter int               `json:"statusFilter"`
	StartTime    int64             `json:"startTime"`
	EndTime      int64             `json:"endTime"`
	StatusLabels map[string]string `json:"statusLabels"`
	SourceLabels map[string]string `json:"sourceLabels"`
}

type CMSExportUserListPayload struct {
	CMSExportHeadersPayload
	Key               string            `json:"key"`
	StartTime         string            `json:"startTime"`
	EndTime           string            `json:"endTime"`
	RechargeWhitelist *int              `json:"rechargeWhitelist"`
	IsAnchor          *int              `json:"isAnchor"`
	UserTypeLabels    map[string]string `json:"userTypeLabels"`
	YesNoLabels       map[string]string `json:"yesNoLabels"`
	BanLabels         map[string]string `json:"banLabels"`
	CancelLabels      map[string]string `json:"cancelLabels"`
}
