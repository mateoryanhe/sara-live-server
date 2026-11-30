package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gmlock"
	"xr-game-server/core/event"
	"xr-game-server/core/xrtoken"
	"xr-game-server/dao/accountdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dao/userlogindevicedao"
	"xr-game-server/dto/authdto"
	"xr-game-server/errercode"
	"xr-game-server/gameevent"
)

// FirebaseLogin 验证 Firebase ID Token; open_id=规范化邮箱, token 无 email 则失败(code=90).
func FirebaseLogin(ctx context.Context, req *authdto.FirebaseLoginReq) (*authdto.FirebaseLoginRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	_, email, err := verifyFirebaseCredentials(ctx, req.IdToken)
	if err != nil {
		if strings.Contains(err.Error(), "no email") {
			return nil, errercode.ErrFirebaseEmailRequired()
		}
		g.Log().Warningf(ctx, "firebase id token verification failed: %v", err)
		return nil, errercode.CreateCode(errercode.LoginFail)
	}
	if err := ensureSimulatorLoginAllowed(ctx, req.DeviceInfo, &SimulatorDenyLogOpt{
		LoginType:  SimulatorLoginTypeFirebase,
		OpenIdHint: email,
		Channel:    FirebaseChannel,
		Email:      email,
	}); err != nil {
		return nil, err
	}

	lockKey := fmt.Sprintf("firebase_login:%s", email)
	gmlock.Lock(lockKey)
	defer gmlock.Unlock(lockKey)

	account := accountdao.FindActiveAccount(email, FirebaseChannel)
	if account == nil {
		account = findActiveAccountByBoundEmail(email)
	}
	isNewUser := false
	if account == nil {
		if err := ensureEmailAvailable(email, 0); err != nil {
			return nil, err
		}
		account = accountdao.RegisterAccount(email, FirebaseChannel)
		isNewUser = true
	} else if err := ensureEmailAvailable(email, account.ID); err != nil {
		return nil, err
	}
	if account == nil || account.ID == 0 {
		return nil, errercode.CreateCode(errercode.LoginFail)
	}
	if account.Ban && account.BanApplyTime != nil && account.BanApplyTime.After(time.Now()) {
		return nil, errercode.CreateCode(errercode.Ban)
	}

	if err := syncFirebaseLoginEmail(account.ID, email); err != nil {
		return nil, err
	}

	httpReq := g.RequestFromCtx(ctx)
	if isNewUser {
		applyRegisterIpInfo(account, httpReq)
	} else {
		applyLoginIpInfo(account, httpReq)
	}
	accountdao.PublishAccountList(email, account.Channel)

	userinfodao.GetUserInfoByUserId(account.ID)
	tokenStr := xrtoken.AddAppToken(account.ID)
	if req.DeviceInfo != nil {
		userlogindevicedao.RefreshLoginDevice(account.ID, req.DeviceInfo)
		userinfodao.SaveRegisterInfo(account.ID, req.DeviceInfo)
	}
	userinfodao.SaveCancelCode(account.ID)
	if isNewUser {
		if req.DeviceInfo != nil {
			userinfodao.TrySetPromotionChannelPairFromDevice(account.ID, req.DeviceInfo)
		}
		ev := gameevent.NewRegisterEventDataFromCtxWithDevice(ctx, account.ID, time.Now(), req.DeviceInfo)
		ev.RegisterAccountChannel = account.Channel
		ev.RegisterPromotionPlatform = userinfodao.SaveRegisterPromotionPlatform(ctx, account.ID, account.Channel)
		userinfodao.SaveRegisterClientPlatform(ctx, account.ID)
		event.Pub(gameevent.RegisterEvent, ev)
	}
	publishAppLoginEvent(ctx, account.ID)

	return &authdto.FirebaseLoginRes{
		Token:     fmt.Sprintf("%v.%s", account.ID, tokenStr),
		IsNewUser: isNewUser,
	}, nil
}