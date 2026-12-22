package app

import "testing"

func TestListenAddress(t *testing.T) {
	for _, tc := range []struct{ flag, want string }{
		{"", "127.0.0.1:3000"},
		{"false", "127.0.0.1:3000"},
		{"unexpected", "127.0.0.1:3000"},
		{"true", "0.0.0.0:3000"},
	} {
		t.Setenv("ECHOCHAT_DEVCONTAINER", tc.flag)
		if got := listenAddress(); got != tc.want {
			t.Errorf("ECHOCHAT_DEVCONTAINER=%q: got %q, want %q", tc.flag, got, tc.want)
		}
	}
}
