package domain

import "testing"

func TestSKU(t *testing.T) {
	if got := FormatSKU("FIL-OLE", 7); got != "FIL-OLE-0007" {
		t.Errorf("got %q", got)
	}
	if got := FormatSKU("FIL", 12345); got != "FIL-12345" {
		t.Errorf("got %q", got)
	}
	if got := NormalizeSKU(" fil-1 "); got != "FIL-1" {
		t.Errorf("got %q", got)
	}
	for s, want := range map[string]bool{"FI": true, "01": true, "FILTR": true, "F": false, "FILTRO": false, "F-1": false, "ÓLE": false, "": false} {
		if ValidSKUPrefix(s) != want {
			t.Errorf("prefix %q: want %v", s, want)
		}
	}
}
