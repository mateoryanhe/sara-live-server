package call

import (
	"testing"
	"time"
)

func TestCallScreenshotWeekDir(t *testing.T) {
	at := time.Date(2026, 12, 7, 1, 0, 0, 0, time.Local)
	if got := callScreenshotWeekDir(at); got != "call-screenshot/20261207" {
		t.Fatalf("current week dir = %s", got)
	}
	if got := previousCallScreenshotWeekDir(at); got != "call-screenshot/20261130" {
		t.Fatalf("previous week dir = %s", got)
	}
	sunday := time.Date(2026, 12, 6, 23, 0, 0, 0, time.Local)
	if got := callScreenshotWeekDir(sunday); got != "call-screenshot/20261130" {
		t.Fatalf("sunday week dir = %s", got)
	}
}

func TestCallScreenshotImageExt(t *testing.T) {
	if !isImageExt("shot.PNG") || !isImageExt("a.webp") {
		t.Fatal("image ext should be accepted")
	}
	if isImageExt("shot.mp4") || isImageExt("shot") {
		t.Fatal("non-image ext should be rejected")
	}
}
