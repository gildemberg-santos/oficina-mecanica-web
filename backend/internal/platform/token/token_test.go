package token

import "testing"

func TestNew(t *testing.T) {
	plain, hash, err := New()
	if err != nil || plain == hash || Hash(plain) != hash {
		t.Fatal("unexpected token")
	}
}
