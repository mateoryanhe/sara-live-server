package attrreport

import (
	"strings"
	"testing"

	userentity "xr-game-server/entity/user"
)

func TestIsGooglePlayInstallAdInfo(t *testing.T) {
	play := `{"installReferrer":"utm_source=google-play\u0026utm_medium=organic","referrerClickTimestampSeconds":0,"installBeginTimestampSeconds":1796106706,"referrerClickTimestampServerSeconds":0,"installBeginTimestampServerSeconds":1796106706,"installVersion":"1.0.14","googlePlayInstantParam":false}`
	if !IsGooglePlayInstallAdInfo(play) {
		t.Fatal("organic play referrer should count")
	}
	notSet := `{"installReferrer":"utm_source=(not set)&utm_medium=(not set)","referrerClickTimestampSeconds":1,"installBeginTimestampSeconds":2,"referrerClickTimestampServerSeconds":1,"installBeginTimestampServerSeconds":2,"installVersion":"1.0.13","googlePlayInstantParam":false}`
	if !IsGooglePlayInstallAdInfo(notSet) {
		t.Fatal("not set referrer with sdk fields should count")
	}
	if IsGooglePlayInstallAdInfo(`{"installReferrer":"utm_source=google-play"}`) {
		t.Fatal("utm source alone should not count")
	}
	if IsGooglePlayInstallAdInfo("tjuserid=abc") || IsGooglePlayInstallAdInfo("") {
		t.Fatal("plain string should not count")
	}
}

func TestNormalizeReportedAdInfo(t *testing.T) {
	if got := NormalizeReportedAdInfo("  hello  "); got != "hello" {
		t.Fatalf("trim: got %q", got)
	}
	long := strings.Repeat("a", maxReportedAdInfoRunes+10)
	got := NormalizeReportedAdInfo(long)
	if utf8RuneCount(got) != maxReportedAdInfoRunes {
		t.Fatalf("truncate: got len %d", utf8RuneCount(got))
	}
}

func utf8RuneCount(s string) int {
	return len([]rune(s))
}

func TestNormalizeReportedIPv4IPv6(t *testing.T) {
	if got := NormalizeReportedIPv4("1.2.3.4"); got != "1.2.3.4" {
		t.Fatalf("v4=%q", got)
	}
	if got := NormalizeReportedIPv4("2001:db8::1"); got != "" {
		t.Fatalf("v4 from v6=%q", got)
	}
	if got := NormalizeReportedIPv6("2001:db8::1"); got != "2001:db8::1" {
		t.Fatalf("v6=%q", got)
	}
}

func TestResolveAcceptClientIPsPreferAttr(t *testing.T) {
	attr := &userentity.UserRegisterUrlAttr{
		ClientIPsReported: true,
		ClientIPv4:        "10.0.0.1",
		ClientIPv6:        "2001:db8::2",
	}
	ip, v4, v6 := resolveAcceptClientIPs(attr, "9.9.9.9")
	if ip != "10.0.0.1" || v4 != "10.0.0.1" || v6 != "2001:db8::2" {
		t.Fatalf("prefer attr: ip=%q v4=%q v6=%q", ip, v4, v6)
	}
	attr = &userentity.UserRegisterUrlAttr{ClientIPv6: "2001:db8::2"}
	ip, v4, v6 = resolveAcceptClientIPs(attr, "9.9.9.9")
	if ip != "9.9.9.9" || v4 != "9.9.9.9" || v6 != "2001:db8::2" {
		t.Fatalf("fill missing v4: ip=%q v4=%q v6=%q", ip, v4, v6)
	}
	ip, v4, v6 = resolveAcceptClientIPs(nil, "1.2.3.4")
	if ip != "1.2.3.4" || v4 != "1.2.3.4" || v6 != "" {
		t.Fatalf("fallback only: ip=%q v4=%q v6=%q", ip, v4, v6)
	}
}
