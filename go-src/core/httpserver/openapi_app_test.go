package httpserver

import "testing"

func TestIsAppOpenApiGuildLeaderH5Route(t *testing.T) {
	keep := []string{
		"/guild/cmsMyGuildAnchorVideoCallRevenueLogList",
		"/guild/cmsMyGuildAnchorVideoCallTotalList",
		"/guild/cmsMyGuildAnchorDailyEffectiveLiveLogList",
		"/guild/getMyGuildProfile",
	}
	for _, route := range keep {
		if !isAppOpenApiGuildLeaderH5Route(route) {
			t.Fatalf("expected guild leader H5 route kept in app openapi: %s", route)
		}
	}
	if isAppOpenApiGuildLeaderH5Route("/guild/cmsMyGuildAnchorDailyEffectiveLiveList") {
		t.Fatal("CMS 后台多主播每日流水不应保留在 App OpenAPI")
	}
}