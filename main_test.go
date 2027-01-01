package main

import "testing"

func TestListenAddress(t *testing.T) {
	for _, tc := range []struct{ setting, want string }{
		{"", "0.0.0.0:8787"},
		{"127.0.0.1:8787", "127.0.0.1:8787"},
		{"192.0.2.10:9191", "192.0.2.10:9191"},
		{"[::1]:8787", "[::1]:8787"},
	} {
		t.Setenv("ACORNKEEP_LISTEN", tc.setting)
		if got := listenAddress(); got != tc.want {
			t.Errorf("ACORNKEEP_LISTEN=%q gave %q, want %q", tc.setting, got, tc.want)
		}
	}
}
