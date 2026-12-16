package controller

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/userinfodto"
	"xr-game-server/module/auth"
	"xr-game-server/module/currencylog"
	"xr-game-server/module/userinfo"
)

const (
	UserInfoUrl = "/userInfo"
)

type UserInfoController struct {
}

func initUserInfoController() {
	httpserver.RegAPIHandler(UserInfoUrl, "/uploadAvatar", handleUploadAvatar)
	httpserver.RegAPI(UserInfoUrl, &UserInfoController{})
}

// HandleUploadAvatar Sofie 等新前缀复用同一套头像上传解析。
func HandleUploadAvatar(r *ghttp.Request) {
	handleUploadAvatar(r)
}

func (c *UserInfoController) Get(ctx context.Context, req *userinfodto.GetUserInfoReq) (res *userinfodto.GetUserInfoRes, err error) {
	return userinfo.GetUserInfo(ctx, req)
}

func (c *UserInfoController) GetUserExt(ctx context.Context, req *userinfodto.GetUserExtReq) (res *userinfodto.GetUserExtRes, err error) {
	return userinfo.GetUserExt(ctx, req)
}

func (c *UserInfoController) UpdateNickname(ctx context.Context, req *userinfodto.UpdateNicknameReq) (res *userinfodto.UpdateNicknameRes, err error) {
	return userinfo.UpdateNickname(ctx, req)
}

func (c *UserInfoController) UpdateRemark(ctx context.Context, req *userinfodto.UpdateRemarkReq) (res *userinfodto.UpdateRemarkRes, err error) {
	return userinfo.UpdateRemark(ctx, req)
}

func (c *UserInfoController) UpdateGender(ctx context.Context, req *userinfodto.UpdateGenderReq) (res *userinfodto.UpdateGenderRes, err error) {
	return userinfo.UpdateGender(ctx, req)
}

func (c *UserInfoController) UpdateBirthday(ctx context.Context, req *userinfodto.UpdateBirthdayReq) (res *userinfodto.UpdateBirthdayRes, err error) {
	return userinfo.UpdateBirthday(ctx, req)
}

func (c *UserInfoController) GetCurrencyLog(ctx context.Context, req *userinfodto.GetCurrencyLogReq) (res *userinfodto.GetCurrencyLogRes, err error) {
	return currencylog.GetByUserId(ctx, req)
}

func (c *UserInfoController) CancelAccount(ctx context.Context, req *userinfodto.CancelAccountReq) (res *userinfodto.CancelAccountRes, err error) {
	return auth.CancelAccount(ctx, req)
}

func (c *UserInfoController) Feedback(ctx context.Context, req *userinfodto.AppFeedbackReq) (res *userinfodto.AppFeedbackRes, err error) {
	return userinfo.SubmitFeedback(ctx, req)
}

func (c *UserInfoController) Report(ctx context.Context, req *userinfodto.AppReportReq) (res *userinfodto.AppReportRes, err error) {
	return userinfo.SubmitReport(ctx, req)
}

func (c *UserInfoController) ReportAttribution(ctx context.Context, req *userinfodto.ReportAttributionReq) (res *userinfodto.ReportAttributionRes, err error) {
	return userinfo.ReportAttribution(ctx, req)
}

func (c *UserInfoController) ReportRegisterClientIps(ctx context.Context, req *userinfodto.ReportRegisterClientIpsReq) (res *userinfodto.ReportRegisterClientIpsRes, err error) {
	return userinfo.ReportRegisterClientIps(ctx, req)
}

func (c *UserInfoController) GetUserInfoByInviteCode(ctx context.Context, req *userinfodto.GetUserInfoByInviteCodeReq) (res *userinfodto.GetUserInfoByInviteCodeRes, err error) {
	return userinfo.GetUserInfoByInviteCode(ctx, req)
}

func (c *UserInfoController) ReportInviter(ctx context.Context, req *userinfodto.ReportInviterReq) (res *userinfodto.ReportInviterRes, err error) {
	return userinfo.ReportInviter(ctx, req)
}

func (c *UserInfoController) InviteeList(ctx context.Context, req *userinfodto.InviteeListReq) (res *userinfodto.InviteeListRes, err error) {
	return userinfo.InviteeList(ctx, req)
}

func (c *UserInfoController) ReportAnchorWorkStatus(ctx context.Context, req *userinfodto.ReportAnchorWorkStatusReq) (res *userinfodto.ReportAnchorWorkStatusRes, err error) {
	return userinfo.ReportAnchorWorkStatus(ctx, req)
}
