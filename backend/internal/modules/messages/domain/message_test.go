package domain

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	id := "01234567-89ab-4cde-8012-3456789abcde"
	actor := Author{ID: "user"}
	for _, bad := range []string{"", " \t\n", "a\x00b", strings.Repeat("ã", 4001)} {
		if _, err := New("geral", actor, id, bad); err != ErrInvalid {
			t.Errorf("accepted invalid text (%d bytes)", len(bad))
		}
	}
	for _, bad := range []string{"", "not-an-id", "01234567-89ab-1cde-8012-3456789abcde"} {
		if _, err := New("geral", actor, bad, "oi"); err != ErrInvalid {
			t.Errorf("accepted invalid id %q", bad)
		}
	}
	body := strings.Repeat("á", 4000)
	m, err := New("geral", actor, id, " "+body+" ")
	if err != nil || m.Text != body {
		t.Fatal("valid body rejected or truncated")
	}
}
