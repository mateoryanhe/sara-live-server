package controller

import (
	"context"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/accountdto"
	"xr-game-server/module/auth"
	"xr-game-server/module/liveroom"
	"xr-game-server/module/userinfo"
)

const (
	AccountUrl = "/account"
)

type AccountController struct {
}

func initAccountController() {
	httpserver.RegCMS(AccountUrl, &AccountController{})
}

func (a *AccountController) Ban(ctx context.Context, req *accountdto.BanReq) (resp *accountdto.BanRes, e error) {
	return auth.Ban(ctx, req)
}

func (a *AccountController) BanAnchor(ctx context.Context, req *accountdto.BanAnchorReq) (resp *accountdto.BanRes, e error) {
	return liveroom.BanAnchor(ctx, req)
}

func (a *AccountController) UnBanAnchor(ctx context.Context, req *accountdto.UnBanAnchorReq) (bool, error) {
	return liveroom.UnBanAnchor(ctx, req)
}

// SetLiveRoomStatus CMS上架/下架主播直播间
func (a *AccountController) SetLiveRoomStatus(ctx context.Context, req *accountdto.SetLiveRoomStatusReq) (*accountdto.SetLiveRoomStatusRes, error) {
	return liveroom.SetLiveRoomStatus(ctx, req)
}

// OffShelfLiveRoomWithAutoOnShelf CMS下架主播并定时自动上架
func (a *AccountController) OffShelfLiveRoomWithAutoOnShelf(ctx context.Context, req *accountdto.OffShelfLiveRoomWithAutoOnShelfReq) (*accountdto.OffShelfLiveRoomWithAutoOnShelfRes, error) {
	return liveroom.OffShelfLiveRoomWithAutoOnShelf(ctx, req)
}

// BatchOffShelfShowcaseLiveRooms CMS一键批量下架秀场直播间(category=1)
func (a *AccountController) BatchOffShelfShowcaseLiveRooms(ctx context.Context, req *accountdto.BatchOffShelfShowcaseLiveRoomsReq) (*accountdto.BatchOffShelfShowcaseLiveRoomsRes, error) {
	return liveroom.BatchOffShelfShowcaseLiveRooms(ctx, req)
}

// BatchOnShelfShowcaseLiveRooms CMS一键批量上架秀场直播间(category=1)
func (a *AccountController) BatchOnShelfShowcaseLiveRooms(ctx context.Context, req *accountdto.BatchOnShelfShowcaseLiveRoomsReq) (*accountdto.BatchOnShelfShowcaseLiveRoomsRes, error) {
	return liveroom.BatchOnShelfShowcaseLiveRooms(ctx, req)
}

func (a *AccountController) SetLiveRoomCover(ctx context.Context, req *accountdto.SetLiveRoomCoverReq) (*accountdto.SetLiveRoomCoverRes, error) {
	return liveroom.SetLiveRoomCover(ctx, req)
}

func (a *AccountController) UnBan(ctx context.Context, req *accountdto.UnBanReq) (bool, error) {
	return auth.UnBan(ctx, req)
}

func (a *AccountController) CancelUser(ctx context.Context, req *accountdto.CancelReq) (bool, error) {
	return auth.CancelUser(ctx, req)
}

func (a *AccountController) UnCancelUser(ctx context.Context, req *accountdto.UnCancelReq) (bool, error) {
	return auth.UnCancelUser(ctx, req)
}

func (a *AccountController) QueryUserInfo(ctx context.Context, req *accountdto.QueryUserInfoReq) (res *httpserver.CMSQueryResp, err error) {
	return userinfo.QueryUserInfo(ctx, req)
}

func (a *AccountController) GetUserDetail(ctx context.Context, req *accountdto.GetUserDetailReq) (*accountdto.GetUserDetailRes, error) {
	return userinfo.QueryUserDetail(ctx, req)
}

// CMSInviteeList CMS分页查询某用户邀请的下级用户
func (a *AccountController) CMSInviteeList(ctx context.Context, req *accountdto.CMSInviteeListReq) (*httpserver.CMSQueryResp, error) {
	return userinfo.GetCMSInviteeList(ctx, req)
}

// CMSInviteLogList CMS分页查询全局邀请日志
func (a *AccountController) CMSInviteLogList(ctx context.Context, req *accountdto.CMSInviteLogListReq) (*httpserver.CMSQueryResp, error) {
	return userinfo.GetCMSInviteLogList(ctx, req)
}

func (a *AccountController) QueryAnchorList(ctx context.Context, req *accountdto.QueryAnchorListReq) (res *httpserver.CMSQueryResp, err error) {
	return liveroom.QueryAnchorList(ctx, req)
}

// PlatformAnchorListForVisibility 可见性管理页拉取全部平台主播。
func (a *AccountController) PlatformAnchorListForVisibility(ctx context.Context, req *accountdto.PlatformAnchorListForVisibilityReq) (*httpserver.CMSQueryResp, error) {
	return liveroom.GetPlatformAnchorListForVisibility(ctx, req)
}

// PlatformAnchorVisibilityList 查询平台主播已授权 CMS 用户。
func (a *AccountController) PlatformAnchorVisibilityList(ctx context.Context, req *accountdto.PlatformAnchorVisibilityListReq) (*accountdto.PlatformAnchorVisibilityListRes, error) {
	return liveroom.GetPlatformAnchorVisibilityList(ctx, req)
}

// PlatformAnchorVisibilityByUserList 查询 CMS 用户已授权平台主播。
func (a *AccountController) PlatformAnchorVisibilityByUserList(ctx context.Context, req *accountdto.PlatformAnchorVisibilityByUserListReq) (*accountdto.PlatformAnchorVisibilityByUserListRes, error) {
	return liveroom.GetPlatformAnchorVisibilityByUserList(ctx, req)
}

func (a *AccountController) GrantPlatformAnchorVisibility(ctx context.Context, req *accountdto.GrantPlatformAnchorVisibilityReq) (*accountdto.GrantPlatformAnchorVisibilityRes, error) {
	return liveroom.GrantPlatformAnchorVisibility(ctx, req)
}

func (a *AccountController) BatchGrantPlatformAnchorVisibility(ctx context.Context, req *accountdto.BatchGrantPlatformAnchorVisibilityReq) (*accountdto.BatchGrantPlatformAnchorVisibilityRes, error) {
	return liveroom.BatchGrantPlatformAnchorVisibility(ctx, req)
}

func (a *AccountController) RevokePlatformAnchorVisibility(ctx context.Context, req *accountdto.RevokePlatformAnchorVisibilityReq) (*accountdto.RevokePlatformAnchorVisibilityRes, error) {
	return liveroom.RevokePlatformAnchorVisibility(ctx, req)
}

func (a *AccountController) BatchRevokePlatformAnchorVisibility(ctx context.Context, req *accountdto.BatchRevokePlatformAnchorVisibilityReq) (*accountdto.BatchRevokePlatformAnchorVisibilityRes, error) {
	return liveroom.BatchRevokePlatformAnchorVisibility(ctx, req)
}

func (a *AccountController) GetAnchorDetail(ctx context.Context, req *accountdto.GetAnchorDetailReq) (*accountdto.GetAnchorDetailRes, error) {
	return liveroom.QueryAnchorDetail(ctx, req)
}

func (a *AccountController) GetAnchorDailyEffectiveLiveList(ctx context.Context, req *accountdto.GetAnchorDailyEffectiveLiveListReq) (*httpserver.CMSQueryResp, error) {
	return liveroom.QueryAnchorDailyEffectiveLiveList(ctx, req)
}

// QueryOffShelfLiveRoomList CMS回收站:查询已下架直播间
func (a *AccountController) QueryOffShelfLiveRoomList(ctx context.Context, req *accountdto.QueryOffShelfLiveRoomListReq) (res *httpserver.CMSQueryResp, err error) {
	return liveroom.QueryOffShelfLiveRoomList(ctx, req)
}

func (a *AccountController) SetAnchor(ctx context.Context, req *accountdto.SetAnchorReq) (*accountdto.SetAnchorRes, error) {
	return liveroom.SetAnchor(ctx, req)
}

func (a *AccountController) SetSeniorAnchor(ctx context.Context, req *accountdto.SetSeniorAnchorReq) (*accountdto.SetSeniorAnchorRes, error) {
	return liveroom.SetSeniorAnchor(ctx, req)
}

func (a *AccountController) BatchSetAnchor(ctx context.Context, req *accountdto.BatchSetAnchorReq) (*accountdto.BatchSetAnchorRes, error) {
	return liveroom.BatchSetAnchor(ctx, req)
}

func (a *AccountController) BatchSetSeniorAnchor(ctx context.Context, req *accountdto.BatchSetSeniorAnchorReq) (*accountdto.BatchSetAnchorRes, error) {
	return liveroom.BatchSetSeniorAnchor(ctx, req)
}

func (a *AccountController) SetUserType(ctx context.Context, req *accountdto.SetUserTypeReq) (*accountdto.SetUserTypeRes, error) {
	return userinfo.SetUserType(ctx, req)
}

func (a *AccountController) SetUserAvatar(ctx context.Context, req *accountdto.SetUserAvatarReq) (*accountdto.SetUserAvatarRes, error) {
	return userinfo.SetUserAvatar(ctx, req)
}

func (a *AccountController) SetCanRank(ctx context.Context, req *accountdto.SetCanRankReq) (*accountdto.SetCanRankRes, error) {
	return userinfo.SetCanRank(ctx, req)
}

func (a *AccountController) SetRechargeWhitelist(ctx context.Context, req *accountdto.SetRechargeWhitelistReq) (*accountdto.SetRechargeWhitelistRes, error) {
	return userinfo.SetRechargeWhitelist(ctx, req)
}

func (a *AccountController) SetAppWhitelist(ctx context.Context, req *accountdto.SetAppWhitelistReq) (*accountdto.SetAppWhitelistRes, error) {
	return userinfo.SetAppWhitelist(ctx, req)
}

// ExitGuild CMS主播退出工会(将工会ID置为0)
func (a *AccountController) ExitGuild(ctx context.Context, req *accountdto.ExitGuildReq) (*accountdto.ExitGuildRes, error) {
	return liveroom.ExitGuild(ctx, req)
}

// SetPlatformAnchorType CMS设置平台主播类型
func (a *AccountController) SetPlatformAnchorType(ctx context.Context, req *accountdto.SetPlatformAnchorTypeReq) (*accountdto.SetPlatformAnchorTypeRes, error) {
	return liveroom.SetPlatformAnchorType(ctx, req)
}

// BatchImmediateSettlePlatformAnchors CMS批量立即结算平台主播。
func (a *AccountController) BatchImmediateSettlePlatformAnchors(ctx context.Context, req *accountdto.BatchImmediateSettlePlatformAnchorsReq) (*accountdto.BatchImmediateSettlePlatformAnchorsRes, error) {
	return liveroom.BatchImmediateSettlePlatformAnchors(ctx, req)
}

// BatchResetPlatformAnchorUnsettledIncome CMS批量清零平台主播未结算收益。
func (a *AccountController) BatchResetPlatformAnchorUnsettledIncome(ctx context.Context, req *accountdto.BatchResetPlatformAnchorUnsettledIncomeReq) (*accountdto.BatchResetPlatformAnchorUnsettledIncomeRes, error) {
	return liveroom.BatchResetPlatformAnchorUnsettledIncome(ctx, req)
}

// GetAnchorTransferInfo CMS 获取平台主播转账信息。
func (a *AccountController) GetAnchorTransferInfo(ctx context.Context, req *accountdto.GetAnchorTransferInfoReq) (*accountdto.GetAnchorTransferInfoRes, error) {
	return liveroom.GetAnchorTransferInfo(ctx, req)
}

// SaveAnchorTransferInfo CMS 保存平台主播转账信息。
func (a *AccountController) SaveAnchorTransferInfo(ctx context.Context, req *accountdto.SaveAnchorTransferInfoReq) (*accountdto.SaveAnchorTransferInfoRes, error) {
	return liveroom.SaveAnchorTransferInfo(ctx, req)
}
