package apppkg

import "testing"

func TestViewerTriggeredRisk(t *testing.T) {
	unlock := []string{"ID", "BR"}
	if viewerTriggeredRisk(false, true, "US", unlock) {
		t.Fatal("risk off")
	}
	if !viewerTriggeredRisk(true, true, "ID", unlock) {
		t.Fatal("google play")
	}
	if viewerTriggeredRisk(true, false, "id", unlock) {
		t.Fatal("unlock country")
	}
	if !viewerTriggeredRisk(true, false, "US", unlock) {
		t.Fatal("outside unlock countries")
	}
	if !viewerTriggeredRisk(true, false, "", unlock) {
		t.Fatal("unknown country")
	}
}
