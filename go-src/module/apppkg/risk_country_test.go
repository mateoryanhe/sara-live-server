package apppkg

import "testing"

func TestReplaceRiskCountryCodesOverwritesWithTheFullSelection(t *testing.T) {
	got, err := ReplaceRiskCountryCodes([]string{"id", "US", "id", "BR"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"BR", "ID", "US"}
	if len(got) != len(want) {
		t.Fatalf("codes=%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("codes=%v want=%v", got, want)
		}
	}
}

func TestReplaceRiskCountryCodesRejectsUnknownCountry(t *testing.T) {
	if _, err := ReplaceRiskCountryCodes([]string{"ZZ"}); err == nil {
		t.Fatal("expected unknown country to be rejected")
	}
}

func TestReplaceRiskCountryCodesAllowsClearing(t *testing.T) {
	got, err := ReplaceRiskCountryCodes(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("codes=%v", got)
	}
}
