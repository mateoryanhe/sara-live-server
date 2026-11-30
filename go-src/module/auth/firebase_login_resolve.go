package auth

import (
	"xr-game-server/dao/userinfodao"
	"xr-game-server/errercode"
)

func syncFirebaseLoginEmail(accountId uint64, email string) error {
	email = normalizeEmailKey(email)
	ext := userinfodao.GetUserExtByUserId(accountId)
	if ext == nil {
		return errercode.CreateCode(errercode.SysError)
	}
	boundEmail := normalizeEmailKey(ext.Email)
	if boundEmail != "" && boundEmail != email {
		return errercode.CreateCode(errercode.LoginFail)
	}
	if boundEmail == "" {
		setUserExtEmailFirstWrite(accountId, email)
	} else {
		userinfodao.PublishEmailUserIdCache(email, accountId)
	}
	return nil
}