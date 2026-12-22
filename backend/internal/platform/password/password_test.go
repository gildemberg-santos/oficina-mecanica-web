package password

import "testing"

func TestHashVerify(t *testing.T) {
	h, err := Hash("segredo123")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := Verify("segredo123", h); !ok || err != nil {
		t.Fatal("expected match")
	}
	if ok, _ := Verify("outra", h); ok {
		t.Fatal("expected mismatch")
	}
	if _, err := Verify("x", "invalid"); err == nil {
		t.Fatal("expected format error")
	}
}
