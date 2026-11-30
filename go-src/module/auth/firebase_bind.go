package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gmlock"
	"xr-game-server/core/httpserver"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/authdto"
	"xr-game-server/errercode"
)

// BindFirebase 将 Firebase Token 中的邮箱绑定到当前登录账号(须含 email; 不写 firebase_uid).
func BindFirebase(ctx context.Context, req *authdto.BindFirebaseReq) (*authdto.BindFirebaseRes, error) {
	userId := httpserver.GetAuthId(ctx)
	if userId == 0 {
		return nil, errercode.CreateCode(errercode.EmptyUserId)
	}
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	_, email, err := verifyFirebaseCredentials(ctx, req.IdToken)
	if err != nil {
		if strings.Contains(err.Error(), "no email") {
			return nil, errercode.ErrFirebaseEmailRequired()
		}
		g.Log().Warningf(ctx, "firebase bind token verification failed userId=%d: %v", userId, err)
		return nil, errercode.CreateCode(errercode.LoginFail)
	}

	lockKey := fmt.Sprintf("firebase_bind:%s", email)
	gmlock.Lock(lockKey)
	defer gmlock.Unlock(lockKey)

	ext := userinfodao.GetUserExtByUserId(userId)
	if ext == nil {
		return nil, errercode.CreateCode(errercode.SysError)
	}
	current := normalizeEmailKey(ext.Email)
	if current != "" {
		if current == email {
			return &authdto.BindFirebaseRes{Success: true}, nil
		}
		return nil, errercode.CreateCode(errercode.FirebaseAlreadyBound)
	}
	if err := ensureEmailAvailable(email, userId); err != nil {
		return nil, err
	}
	setUserExtEmailFirstWrite(userId, email)
	userinfodao.PublishEmailUserIdCache(email, userId)
	return &authdto.BindFirebaseRes{Success: true}, nil
}