package domain

import "testing"

func TestSKU(t *testing.T) {
	if got := FormatSKU("FIL", 7); got != "FIL-0007" || !ValidSKU(got) {
		t.Errorf("got %q", got)
	}
	if got := FormatSKU("FIL", 12345); got != "FIL-12345" {
		t.Errorf("got %q", got)
	}
	if got := NormalizeSKU(" fil-1 "); got != "FIL-1" {
		t.Errorf("got %q", got)
	}
	for _, s := range []string{"", "-A", "A B", "ÓLEO", "a", "0123456789012345678901234567890"} {
		if ValidSKU(s) {
			t.Errorf("sku %q accepted", s)
		}
	}
	for s, want := range map[string]bool{"FI": true, "FILTR": true, "F": false, "FILTRO": false, "F-1": false, "": false} {
		if ValidSKUPrefix(s) != want {
			t.Errorf("prefix %q: want %v", s, want)
		}
	}
}
