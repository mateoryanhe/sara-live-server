package userinfo

import (
	"context"
	"strings"

	"xr-game-server/constants/country"
	"xr-game-server/dao/accountdao"
	"xr-game-server/dao/apkpromotionchanneldao"
	"xr-game-server/dao/channelpaydao"
	"xr-game-server/dao/guilddao"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/promotionchannelurldao"
	"xr-game-server/dao/userattributionreportdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dao/userlogindevicedao"
	"xr-game-server/dao/userloginlocationdao"
	"xr-game-server/dao/userwithdrawdao"
	"xr-game-server/dto/accountdto"
	rechargeentity "xr-game-server/entity/recharge"
	userentity "xr-game-server/entity/user"
	"xr-game-server/errercode"
	"xr-game-server/module/ipgeo"
	"xr-game-server/module/promotionattribution"
	"xr-game-server/module/upload"
)

// QueryUserDetail CMS获取用户详情
func QueryUserDetail(_ context.Context, req *accountdto.GetUserDetailReq) (*accountdto.GetUserDetailRes, error) {
	account := accountdao.GetAccountById(req.UserId)
	if account == nil || account.ID == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	userInfo := userinfodao.GetUserInfoFromDB(req.UserId)
	userExt := userinfodao.GetUserExtFromDB(req.UserId)
	return &accountdto.GetUserDetailRes{
		Account:                     toUserAccountDetailItem(account, userloginlocationdao.GetByUserId(req.UserId)),
		Profile:                     toUserProfileDetailItem(userInfo, req.UserId),
		Wallet:                      toUserWalletDetailItem(userInfo),
		UserExt:                     toUserExtDetailItem(userExt),
		PromotionAttribution:        toUserPromotionAttributionDetailItem(userExt),
		RegisterUrlAttr:             toUserRegisterUrlAttrDetailItem(userinfodao.FindUserRegisterUrlAttrByUserId(req.UserId)),
		AppsFlyerAttributionReports: toUserAppsFlyerAttributionReportItems(userattributionreportdao.ListByUserId(req.UserId)),
		CumulativeStat:              toUserCumulativeStatDetailItem(userinfodao.GetUserCumulativeStatFromDB(req.UserId)),
		LoginDevice:                 toUserLoginDeviceDetailItem(userlogindevicedao.GetUserLoginDeviceFromDB(req.UserId)),
		ChannelPayProfile:           toUserChannelPayProfileDetailItem(channelpaydao.GetExisting(req.UserId)),
		WithdrawPayout:              toUserWithdrawPayoutDetailItem(userwithdrawdao.GetUserPayoutInfo(req.UserId)),
	}, nil
}

func toUserRegisterUrlAttrDetailItem(row *userentity.UserRegisterUrlAttr) *accountdto.UserRegisterUrlAttrDetailItem {
	if row == nil || row.ID == 0 {
		return nil
	}
	if !row.HasValues() && !row.ClientIPsReported && strings.TrimSpace(row.AdInfo) == "" {
		return nil
	}
	item := &accountdto.UserRegisterUrlAttrDetailItem{
		Type:              strings.TrimSpace(row.Type),
		Ch:                strings.TrimSpace(row.Ch),
		TjUserId:          strings.TrimSpace(row.TjUserId),
		AcceptLanguage:    strings.TrimSpace(row.AcceptLanguage),
		AcceptReported:    row.AcceptReported,
		ClientIpv4:        strings.TrimSpace(row.ClientIPv4),
		ClientIpv6:        strings.TrimSpace(row.ClientIPv6),
		ClientIpsReported: row.ClientIPsReported,
		AdInfo:            strings.TrimSpace(row.AdInfo),
	}
	if !row.CreatedAt.IsZero() {
		createdAt := row.CreatedAt
		item.CreatedAt = &createdAt
	}
	if !row.UpdatedAt.IsZero() {
		updatedAt := row.UpdatedAt
		item.UpdatedAt = &updatedAt
	}
	return item
}

func toUserWithdrawPayoutDetailItem(row *userentity.UserPayoutInfo) *accountdto.UserWithdrawPayoutDetailItem {
	if row == nil || row.ID == 0 {
		return nil
	}
	updatedAt := ""
	if !row.UpdatedAt.IsZero() {
		updatedAt = row.UpdatedAt.Format("2006-01-02 15:04:05")
	}
	countryCode := strings.ToUpper(strings.TrimSpace(row.CountryCode))
	currency := strings.ToUpper(strings.TrimSpace(row.Currency))
	if countryCode == "" && currency != "" {
		countryCode = country.HaiPayPayoutCountryFromCurrency(currency)
	}
	if currency == "" && countryCode != "" {
		currency = country.HaiPayPayoutCurrency(countryCode)
	}
	return &accountdto.UserWithdrawPayoutDetailItem{
		CountryCode:  countryCode,
		Currency:     currency,
		AccountType:  strings.ToUpper(strings.TrimSpace(row.AccountType)),
		PayeeName:    row.PayeeName,
		Phone:        row.Phone,
		Email:        row.Email,
		BankName:     row.BankName,
		AccountNo:    row.AccountNo,
		BankCode:     row.BankCode,
		IdentifyType: row.IdentifyType,
		Address1:     row.Address1,
		Address2:     row.Address2,
		Address3:     row.Address3,
		PostalCode:   row.PostalCode,
		Remark:       row.Remark,
		UpdatedAt:    updatedAt,
	}
}

func toUserChannelPayProfileDetailItem(row *rechargeentity.ChannelPayUserProfile) *accountdto.UserChannelPayProfileDetailItem {
	if row == nil || row.ID == 0 {
		return &accountdto.UserChannelPayProfileDetailItem{}
	}
	return &accountdto.UserChannelPayProfileDetailItem{
		Name:  strings.TrimSpace(row.Name),
		Email: strings.TrimSpace(row.Email),
	}
}

func toUserAccountDetailItem(account *userentity.Account, location *userentity.UserLoginLocation) *accountdto.UserAccountDetailItem {
	if account == nil {
		return nil
	}
	item := &accountdto.UserAccountDetailItem{
		ID:            account.ID,
		OpenId:        account.OpenId,
		Channel:       account.Channel,
		PhoneAreaCode: account.PhoneAreaCode,
		Ban:           account.Ban,
		BanTime:       account.BanTime,
		BanApplyTime:  account.BanApplyTime,
		Cancel:        account.Cancel,
	}
	if location != nil {
		item.IP = location.IP
		item.RegisterIp = location.RegisterIp
		item.RegisterCountry = ipgeo.FormatCountryDisplay(location.RegisterCountry)
		item.LoginCountry = ipgeo.FormatCountryDisplay(location.LoginCountry)
	}
	if !account.CreatedAt.IsZero() {
		createdAt := account.CreatedAt
		item.CreatedAt = &createdAt
	}
	return item
}

func toUserProfileDetailItem(info *userentity.UserInfo, userId uint64) *accountdto.UserProfileDetailItem {
	if info == nil || info.ID == 0 {
		item := &accountdto.UserProfileDetailItem{
			GuildId: liveroomdao.GetAnchorGuildId(userId),
		}
		fillUserProfileGuildName(item)
		return item
	}
	item := &accountdto.UserProfileDetailItem{
		Nickname:        info.Nickname,
		Phone:           info.Phone,
		Avatar:          upload.ResolveAvatarUrlForUser(info.ID, info.Avatar),
		Remark:          info.Remark,
		ShareCode:       info.ShareCode,
		UserType:        info.UserType,
		IsAnchor:        info.IsAnchor(),
		InviterId:       info.InviterId,
		VipLevel:        info.VipLevel,
		LastLoginTime:   info.LastLoginTime,
		LiveRoomId:      info.LiveRoomId,
		LiveRoomVer:     info.LiveRoomVer,
		Gender:          info.Gender,
		Birthday:        info.Birthday,
		BotAnchorStatus: info.BotAnchorStatus,
		GuildId:         liveroomdao.GetAnchorGuildId(info.ID),
	}
	fillUserProfileGuildName(item)
	if !info.UpdatedAt.IsZero() {
		updatedAt := info.UpdatedAt
		item.UpdatedAt = &updatedAt
	}
	return item
}

func fillUserProfileGuildName(item *accountdto.UserProfileDetailItem) {
	if item == nil || item.GuildId == 0 {
		return
	}
	guild := guilddao.GetGuildByIdFromDB(item.GuildId)
	if guild == nil {
		return
	}
	item.GuildName = guild.Name
}

func toUserWalletDetailItem(info *userentity.UserInfo) *accountdto.UserWalletDetailItem {
	if info == nil || info.ID == 0 {
		return &accountdto.UserWalletDetailItem{}
	}
	return &accountdto.UserWalletDetailItem{
		Gold:    info.Gold,
		Diamond: info.Diamond,
	}
}

func toUserExtDetailItem(ext *userentity.UserExt) *accountdto.UserExtDetailItem {
	if ext == nil || ext.ID == 0 {
		return nil
	}
	item := &accountdto.UserExtDetailItem{
		CanRank:                   ext.CanRank,
		PrettyId:                  ext.PrettyId,
		PackageName:               ext.PackageName,
		AppVersion:                ext.AppVersion,
		FollowCount:               ext.FollowCount,
		FollowerCount:             ext.FollowerCount,
		CancelCode:                ext.CancelCode,
		CancelCodeExpireAt:        ext.CancelCodeExpireAt,
		RechargeWhitelist:         ext.RechargeWhitelist,
		AppWhitelist:              ext.AppWhitelist,
		ShortVideoUnsettledIncome: ext.ShortVideoUnsettledIncome,
		Email:                     ext.Email,
		ApkPromotionChannel:       strings.TrimSpace(ext.ApkPromotionChannel),
		ApkPromotionChannelName:   resolveApkPromotionChannelName(ext.ApkPromotionChannel),
		PromotionChannelCode:      ext.PromotionChannelCode,
		RegisterPromotionPlatform: strings.TrimSpace(ext.RegisterPromotionPlatform),
		RegisterClientPlatform:    strings.TrimSpace(ext.RegisterClientPlatform),
	}
	if !ext.UpdatedAt.IsZero() {
		updatedAt := ext.UpdatedAt
		item.UpdatedAt = &updatedAt
	}
	return item
}

func toUserPromotionAttributionDetailItem(ext *userentity.UserExt) *accountdto.UserPromotionAttributionDetailItem {
	if ext == nil || ext.ID == 0 {
		return nil
	}
	apkCh := strings.TrimSpace(ext.ApkPromotionChannel)
	promoCode := ext.PromotionChannelCode
	if promoCode <= 0 && apkCh != "" {
		if c, ok := promotionattribution.ResolvePromotionURLChannelCodeByApkCh(apkCh); ok {
			promoCode = c
		}
	}
	item := &accountdto.UserPromotionAttributionDetailItem{
		PromotionChannelCode: promoCode,
		ApkChannelCode:       apkCh,
	}
	if promoCode > 0 {
		if urlRow := promotionchannelurldao.GetByChannelCode(promoCode); urlRow != nil {
			item.PromotionUrlChannelName = strings.TrimSpace(urlRow.ChannelName)
			item.H5AppChannelCode = strings.TrimSpace(urlRow.H5AppChannelCode)
			item.PromotionLandingUrl = strings.TrimSpace(urlRow.URL)
			item.PromotionUrlApkDownloadUrl = strings.TrimSpace(urlRow.ApkDownloadURL)
		}
	}
	if apkCh != "" {
		if apkRow := apkpromotionchanneldao.GetByChannelCode(apkCh); apkRow != nil {
			item.ApkChannelName = strings.TrimSpace(apkRow.ChannelName)
			item.ApkChannelApkDownloadUrl = strings.TrimSpace(apkRow.ApkDownloadURL)
		}
		if item.H5AppChannelCode == "" {
			if urlRow := promotionchannelurldao.GetByH5AppChannelCode(apkCh); urlRow != nil {
				item.H5AppChannelCode = strings.TrimSpace(urlRow.H5AppChannelCode)
				if item.PromotionChannelCode <= 0 && urlRow.ChannelCode > 0 {
					item.PromotionChannelCode = urlRow.ChannelCode
				}
				if item.PromotionUrlChannelName == "" {
					item.PromotionUrlChannelName = strings.TrimSpace(urlRow.ChannelName)
				}
				if item.PromotionLandingUrl == "" {
					item.PromotionLandingUrl = strings.TrimSpace(urlRow.URL)
				}
				if item.PromotionUrlApkDownloadUrl == "" {
					item.PromotionUrlApkDownloadUrl = strings.TrimSpace(urlRow.ApkDownloadURL)
				}
			}
		}
	}
	return item
}

func resolveApkPromotionChannelName(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	row := apkpromotionchanneldao.GetByChannelCode(code)
	if row == nil {
		return ""
	}
	return strings.TrimSpace(row.ChannelName)
}

func toUserCumulativeStatDetailItem(stat *userentity.UserCumulativeStat) *accountdto.UserCumulativeStatDetailItem {
	if stat == nil || stat.ID == 0 {
		return &accountdto.UserCumulativeStatDetailItem{}
	}
	item := &accountdto.UserCumulativeStatDetailItem{
		TotalRecharge:       stat.TotalRechargeGold,
		TotalWithdraw:       stat.TotalWithdraw,
		TotalPayCount:       stat.TotalPayCount,
		TotalDiamondConsume: stat.TotalDiamondConsume,
		TotalGoldConsume:    stat.TotalGoldConsume,
	}
	if !stat.UpdatedAt.IsZero() {
		updatedAt := stat.UpdatedAt
		item.UpdatedAt = &updatedAt
	}
	return item
}

func toUserAppsFlyerAttributionReportItems(rows []*userentity.UserAttributionReport) []accountdto.UserAppsFlyerAttributionReportItem {
	if len(rows) == 0 {
		return nil
	}
	out := make([]accountdto.UserAppsFlyerAttributionReportItem, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		item := accountdto.UserAppsFlyerAttributionReportItem{
			ID:                 row.ID,
			PackageName:        strings.TrimSpace(row.PackageName),
			AttributionEnabled: row.AttributionEnabled,
			AppsFlyerDevKey:    strings.TrimSpace(row.AppsFlyerDevKey),
			Source:             strings.TrimSpace(row.Source),
			MediaSource:        strings.TrimSpace(row.MediaSource),
			Campaign:           strings.TrimSpace(row.Campaign),
			CreativeId:         strings.TrimSpace(row.CreativeId),
			WebViewUserAgent:   strings.TrimSpace(row.WebViewUserAgent),
			AdvertisingId:      strings.TrimSpace(row.AdvertisingId),
		}
		if !row.CreatedAt.IsZero() {
			createdAt := row.CreatedAt
			item.CreatedAt = &createdAt
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func toUserLoginDeviceDetailItem(device *userentity.UserLoginDevice) *accountdto.UserLoginDeviceDetailItem {
	if device == nil || device.ID == 0 {
		return nil
	}
	item := &accountdto.UserLoginDeviceDetailItem{
		DeviceType:  device.DeviceType,
		DeviceModel: device.DeviceModel,
		CpuModel:    device.CpuModel,
		OsVersion:   device.OsVersion,
		AppVersion:  device.AppVersion,
		DeviceId:    device.DeviceId,
	}
	if !device.UpdatedAt.IsZero() {
		updatedAt := device.UpdatedAt
		item.UpdatedAt = &updatedAt
	}
	return item
}
