package shareappdownload

import (
	"strings"
	"testing"
)

func TestBuildAppShareCodeThreeLines(t *testing.T) {
	oldSnap := getShareTextSnapshot()
	oldURL := GetDownloadUrl()
	t.Cleanup(func() {
		shareTextCache.Store(oldSnap)
		storeApkDownloadURL(oldURL)
	})

	shareTextCache.Store(&shareTextSnapshot{Default: "Join Sofie with me!"})
	storeApkDownloadURL("")
	got := BuildAppShareCode("ABC123")
	want := "Join Sofie with me!\n" + InviteCodeLinePrefix + "ABC123"
	if got != want {
		t.Fatalf("without short url got %q want %q", got, want)
	}

	shareTextCache.Store(&shareTextSnapshot{
		ByPackage: map[string]string{"com.test": "Hi {inviteCode}\nurl={downloadUrl}"},
	})
	got = BuildAppShareCodeForPackage("com.test", "XYZ")
	if strings.Contains(got, "{inviteCode}") || strings.Contains(got, "{downloadUrl}") {
		t.Fatalf("placeholders should be stripped, got %q", got)
	}
	if !strings.HasSuffix(got, "\n"+InviteCodeLinePrefix+"XYZ") && got != InviteCodeLinePrefix+"XYZ" {
		t.Fatalf("invite line should end with labeled code, got %q", got)
	}
}

func TestBuildAppShareCodeInviteOnly(t *testing.T) {
	oldSnap := getShareTextSnapshot()
	oldURL := GetDownloadUrl()
	t.Cleanup(func() {
		shareTextCache.Store(oldSnap)
		storeApkDownloadURL(oldURL)
	})
	shareTextCache.Store(&shareTextSnapshot{})
	storeApkDownloadURL("")
	if got := BuildAppShareCode("CODE"); got != InviteCodeLinePrefix+"CODE" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildPreviewShareCode(t *testing.T) {
	oldSnap := getShareTextSnapshot()
	oldURL := GetDownloadUrl()
	t.Cleanup(func() {
		shareTextCache.Store(oldSnap)
		storeApkDownloadURL(oldURL)
	})
	shareTextCache.Store(&shareTextSnapshot{Default: "Hello"})
	storeApkDownloadURL("")
	got := BuildPreviewShareCode()
	want := "Hello\n" + InviteCodeLinePrefix + PreviewInviteCodePlaceholder
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}