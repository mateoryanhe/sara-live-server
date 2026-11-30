package recharge

import "testing"

func TestIsSubUsdRechargeTierPrice(t *testing.T) {
	threshold := appSubUsdRechargeTierHideThresholdUSD
	cases := []struct {
		price float64
		want  bool
	}{
		{0, false},
		{0.49, true},
		{threshold, false},
		{threshold - 0.0001, true},
		{0.99, false},
	}
	for _, tc := range cases {
		if got := isSubUsdRechargeTierPrice(tc.price); got != tc.want {
			t.Fatalf("price=%v got=%v want=%v", tc.price, got, tc.want)
		}
	}
}