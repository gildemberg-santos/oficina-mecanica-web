package domain

import "testing"

func TestWhatsAppNumber(t *testing.T) {
	for raw, want := range map[string]string{
		"(85) 99999-0000":     "5585999990000",
		"085 99999 0000":      "5585999990000",
		"+55 (85) 99999-0000": "5585999990000",
		"5585999990000":       "5585999990000",
		"(85) 3333-0000":      "558533330000",
		"(55) 99999-0000":     "5555999990000", // DDD 55, não o código do país
		"+351 912 345 678":    "351912345678",
		"":                    "",
		"99999-0000":          "",
		"85 89999-0000":       "",
		"ligar depois":        "",
		"+1":                  "",
		"1585999990000":       "",
	} {
		got, ok := WhatsAppNumber(raw)
		if ok != (want != "") || (ok && got != want) {
			t.Errorf("%q = %q %v, want %q", raw, got, ok, want)
		}
	}
}

func TestMessageNumberFallsBackToMobilePhone(t *testing.T) {
	for _, c := range []struct {
		client Client
		want   string
	}{
		{Client{WhatsApp: "85 99999-0000", Phone: "85 98888-0000"}, "5585999990000"},
		{Client{Phone: "85 98888-0000"}, "5585988880000"},
		{Client{Phone: "85 3333-0000"}, ""},
		{Client{WhatsApp: "errado", Phone: "85 98888-0000"}, ""},
	} {
		got, ok := c.client.MessageNumber()
		if ok != (c.want != "") || (ok && got != c.want) {
			t.Errorf("%+v = %q %v", c.client, got, ok)
		}
	}
}
