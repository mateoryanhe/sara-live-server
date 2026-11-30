package attrreport

import "testing"

func TestFormatTJSystemVersion(t *testing.T) {
	tests := []struct {
		deviceType, osVersion, want string
	}{
		{"android", "13", "android-13"},
		{"Android", "14", "android-14"},
		{"ios", "17.0", "ios-17.0"},
		{"iOS", "16.1", "ios-16.1"},
		{"", "13", "13"},
		{"android", "", "android"},
		{"", "", ""},
	}
	for _, tt := range tests {
		if got := FormatTJSystemVersion(tt.deviceType, tt.osVersion); got != tt.want {
			t.Errorf("FormatTJSystemVersion(%q,%q)=%q want %q", tt.deviceType, tt.osVersion, got, tt.want)
		}
	}
}