package liveroom

import (
	"testing"

	userentity "xr-game-server/entity/user"
)

func TestKeepOneToOneRoomForRisk(t *testing.T) {
	if !keepOneToOneRoomForRisk(userentity.UserTypeSeniorAnchor, true) {
		t.Fatal("whitelist keeps senior anchors")
	}
	if keepOneToOneRoomForRisk(userentity.UserTypeAnchor, true) {
		t.Fatal("whitelist hides ordinary anchors")
	}
	if keepOneToOneRoomForRisk(userentity.UserTypeSeniorAnchor, false) {
		t.Fatal("others hide senior anchors")
	}
	if !keepOneToOneRoomForRisk(userentity.UserTypeAnchor, false) {
		t.Fatal("others keep ordinary anchors")
	}
}
