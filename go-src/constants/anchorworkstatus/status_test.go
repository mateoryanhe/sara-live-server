package anchorworkstatus

import "testing"

func TestIsValid(t *testing.T) {
	if !IsValid(Offline) || !IsValid(Working) {
		t.Fatal("expected 0 and 1 valid")
	}
	if IsValid(2) {
		t.Fatal("expected 2 invalid")
	}
}