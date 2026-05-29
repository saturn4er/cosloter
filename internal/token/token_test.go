package token

import "testing"

func TestNew(t *testing.T) {
	a := New()
	b := New()
	if a == "" {
		t.Fatal("token must not be empty")
	}
	if a == b {
		t.Fatal("two tokens must differ")
	}
	if len(a) < 20 {
		t.Fatalf("token too short: %q", a)
	}
}
