package recharge

import (
	"context"
	"strconv"
	"strings"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/rechargeorderdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/rechargeorderdto"
	"xr-game-server/entity/recharge"
	"xr-game-server/module/apppkg"
)

// CheckOrderRechargeSuccess App 端查询订单是否充值成功
// 若订单待支付且上报 purchaseToken + productId,则 xrpool 异步向 Google 验单并尝试到账
func CheckOrderRechargeSuccess(ctx context.Context, req *rechargeorderdto.AppCheckRechargeOrderSuccessReq) (*rechargeorderdto.AppCheckRechargeOrderSuccessRes, error) {
	userId := httpserver.GetAuthId(ctx)
	orderId, _ := strconv.ParseUint(strings.TrimSpace(req.OrderId), 10, 64)
	if orderId == 0 {
		return &rechargeorderdto.AppCheckRechargeOrderSuccessRes{Success: false}, nil
	}
	order := rechargeorderdao.GetById(orderId)
	if order == nil || order.UserId != userId {
		return &rechargeorderdto.AppCheckRechargeOrderSuccessRes{Success: false}, nil
	}

	purchaseToken := strings.TrimSpace(req.PurchaseToken)
	productId := strings.TrimSpace(req.ProductId)
	packageName := strings.TrimSpace(httpserver.GetPackageNameFromContext(ctx))
	if order.Status == entity.RechargeOrderStatusPending {
		if !apppkg.GooglePlayOrderVerifyEnabledForPackage(packageName) {
			if err := SyncCompleteGooglePlayOrderIfVerifyDisabled(ctx, userId, orderId, packageName, productId, purchaseToken); err != nil {
				return nil, err
			}
		} else if purchaseToken != "" && productId != "" {
			ScheduleGooglePlayPurchaseVerify(ctx, userId, orderId, packageName, productId, purchaseToken)
		}
		if refreshed := rechargeorderdao.GetById(orderId); refreshed != nil && refreshed.UserId == userId {
			order = refreshed
		}
	}

	res := &rechargeorderdto.AppCheckRechargeOrderSuccessRes{
		Success: order.Status == entity.RechargeOrderStatusCompleted,
		Price:   order.Price,
		Gold:    order.Gold,
	}
	if userInfo := userinfodao.GetUserInfoByUserId(userId); userInfo != nil {
		res.GoldBalance = userInfo.Gold
	}
	return res, nil
}
