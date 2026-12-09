package mivya

import "testing"

func TestCallScreenshotOpenAPIRouteMapped(t *testing.T) {
	for _, route := range openAPIDocRoutes {
		if route.OldPath == "/call/saveCallScreenshot" &&
			route.NewPath == "/mivya/ring/storeDirectShot" &&
			route.OldMethod == "post" {
			return
		}
	}
	t.Fatal("mivya openapi map missing saveCallScreenshot")
}
