package errercode

import (
	"testing"

	"xr-game-server/constants/lang"
)

func TestGetMsgWithParamFirebaseEmail(t *testing.T) {
	msg := GetMsgWithParam(InvalidParam, lang.LangZHCN, ParamFirebaseEmailRequired)
	if msg == "" || msg == GetMsg(InvalidParam, lang.LangZHCN) {
		t.Fatalf("expected dedicated firebase email msg, got %q", msg)
	}
	if GetMsgWithParam(InvalidParam, lang.LangZHCN, nil) != GetMsg(InvalidParam, lang.LangZHCN) {
		t.Fatal("param nil should use default InvalidParam text")
	}
}