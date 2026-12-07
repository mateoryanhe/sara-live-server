package attrreport

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dao/userlogindevicedao"
	rechargeentity "xr-game-server/entity/recharge"
)

// tjRechargeArrivedEventName 账号首充用 Purchase,其余到账用 Recharge.
func tjRechargeArrivedEventName(isAccountFirst bool) string {
	if isAccountFirst {
		return EventNamePurchase
	}
	return EventNameRecharge
}

// shouldTJTrackRechargeOrder TJ 充值类事件: 排除后台/币商/白名单/无金额.
func shouldTJTrackRechargeOrder(order *rechargeentity.RechargeOrder) bool {
	if order == nil || order.UserId == 0 {
		return false
	}
	if order.Source == rechargeentity.RechargeOrderSourceManual ||
		order.Source == rechargeentity.RechargeOrderSourceCoinMerchant {
		return false
	}
	if order.PayChannel == rechargeentity.RechargeCfgTypeCoinMerchant {
		return false
	}
	if userinfodao.IsRechargeWhitelist(order.UserId) {
		return false
	}
	return order.Price > 0
}

// shouldPostTJRechargeEvent Purchase/InitiateCheckout 不受 CMS 充值开关约束; 仅 Recharge 看配置.
func shouldPostTJRechargeEvent(eventName string) bool {
	name := strings.TrimSpace(eventName)
	if name == "" {
		return false
	}
	if name != EventNameRecharge {
		return true
	}
	cfg := cfgdao.ResolveAttrReportCfg()
	return cfg != nil && cfg.RechargeEventReportEnabled()
}

// postTJAcceptForRechargeOrder 充值订单 TJ accept(Purchase / InitiateCheckout 等).
func postTJAcceptForRechargeOrder(ctx context.Context, order *rechargeentity.RechargeOrder, eventName string, eventAt time.Time) {
	if order == nil || order.UserId == 0 || strings.TrimSpace(eventName) == "" {
		return
	}
	if !shouldPostTJRechargeEvent(eventName) {
		return
	}
	if !shouldTJTrackRechargeOrder(order) {
		return
	}
	userId := order.UserId
	// 注册事件没成功过就先补打 CompleteRegistration,再发当前这笔.
	tryPostCompleteRegistration(ctx, userId, nil)
	attr := userinfodao.GetUserRegisterUrlAttrRow(userId)
	if attr == nil || strings.TrimSpace(attr.Type) == "" {
		return
	}
	if eventAt.IsZero() {
		eventAt = time.Now()
	}
	fallbackIP := FallbackClientIPFromUserLocation(userId, true)
	clientIP, ipv4, ipv6 := resolveAcceptClientIPs(attr, fallbackIP)
	deviceModel, deviceType, osVersion := "", "", ""
	if dev := userlogindevicedao.GetUserLoginDeviceFromDB(userId); dev != nil {
		deviceModel = strings.TrimSpace(dev.DeviceModel)
		deviceType = strings.TrimSpace(dev.DeviceType)
		osVersion = strings.TrimSpace(dev.OsVersion)
	}
	currency := strings.TrimSpace(order.Currency)
	value := order.Price
	if currency == "" && value > 0 {
		currency = "USD"
	}
	PostAccept(ctx, &AcceptPayload{
		Type:            attr.Type,
		Ch:              attr.Ch,
		TjUserId:        attr.TjUserId,
		UserId:          strconv.FormatUint(userId, 10),
		ClientIPAddress: clientIP,
		ClientIPv4:      ipv4,
		ClientIPv6:      ipv6,
		EventID:         fmt.Sprintf("%d-%d", order.ID, eventAt.Unix()),
		EventName:       eventName,
		EventTime:       eventAt.Unix(),
		Em:              ResolveHashedEmail(userId),
		Ph:              ResolveHashedPhone(userId),
		ActionSource:    DefaultActionSource,
		PhoneModel:      deviceModel,
		SystemVersion:   FormatTJSystemVersion(deviceType, osVersion),
		Country:         ResolveCountryForUser(userId, clientIP),
		Currency:        currency,
		Value:           value,
		AcceptLanguage:  strings.TrimSpace(attr.AcceptLanguage),
		AdInfo:          strings.TrimSpace(attr.AdInfo),
	})
}
