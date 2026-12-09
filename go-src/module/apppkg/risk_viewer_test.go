package apppkg

import "testing"

func TestViewerTriggeredRisk(t *testing.T) {
	if viewerTriggeredRisk(true) {
		t.Fatal("app whitelist is not risk")
	}
	if !viewerTriggeredRisk(false) {
		t.Fatal("not whitelist is risk")
	}
}
