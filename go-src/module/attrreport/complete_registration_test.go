package attrreport

import (
	"testing"

	userentity "xr-game-server/entity/user"
)

func TestResolveWebUAMadidForAccept(t *testing.T) {
	snap := &AfAttributionSnap{WebViewUserAgent: "header-ua", AdvertisingId: "header-madid"}
	af := &userentity.UserAttributionReport{WebViewUserAgent: "db-ua", AdvertisingId: "db-madid"}
	ua, madid := resolveWebUAMadidForAccept(snap, af)
	if ua != "header-ua" || madid != "header-madid" {
		t.Fatalf("header first: ua=%q madid=%q", ua, madid)
	}
	ua, madid = resolveWebUAMadidForAccept(nil, af)
	if ua != "db-ua" || madid != "db-madid" {
		t.Fatalf("fallback db: ua=%q madid=%q", ua, madid)
	}
}

func TestResolveAcceptCh(t *testing.T) {
	attr := &userentity.UserRegisterUrlAttr{Ch: "from-register"}
	if got := resolveAcceptCh(attr, nil); got != "from-register" {
		t.Fatalf("got=%q", got)
	}
	attr.Ch = ""
	af := &userentity.UserAttributionReport{MediaSource: "facebook", Campaign: "spring"}
	if got := resolveAcceptCh(attr, af); got != "facebookspring" {
		t.Fatalf("got=%q want facebookspring", got)
	}
}