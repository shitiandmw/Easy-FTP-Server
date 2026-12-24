package ftpserver

import "testing"

func TestWithoutZoneID(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"windows numeric zone", "fe80::1234:5678:9abc:def0%18", "fe80::1234:5678:9abc:def0"},
		{"zone with leading zero", "fe80::1%8", "fe80::1"},
		{"named zone", "fe80::1%WLAN", "fe80::1"},
		{"plain global address", "240e::1", "240e::1"},
		{"plain link-local address", "fe80::1", "fe80::1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := withoutZoneID(tc.in); got != tc.want {
				t.Fatalf("withoutZoneID(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
