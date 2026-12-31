package upc

import (
	"strings"
	"testing"
)

func TestValidateBarcode(t *testing.T) {
	valid := []string{
		"96385074",       // EAN-8
		"049000006346",   // UPC-A with leading zero
		"3017620422003",  // EAN-13
		"5412322660001",  // EAN-13
		"03017620422003", // GTIN-14
	}
	for _, b := range valid {
		if err := ValidateBarcode(b); err != nil {
			t.Errorf("ValidateBarcode(%q) = %v, want nil", b, err)
		}
	}

	invalid := map[string]string{
		"":                  "empty",
		"abc":               "digits",
		"3017620422004":     "check digit", // Nutella barcode with a wrong check digit
		"12345678":          "check digit",
		"1234567890123":     "check digit",
		"12345":             "digits",
		"12345678901":       "digits",
		"12345678901234567": "digits",
		"4 9000 0063 46":    "digits",
	}
	for b, want := range invalid {
		err := ValidateBarcode(b)
		if err == nil {
			t.Errorf("ValidateBarcode(%q) = nil, want error", b)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("ValidateBarcode(%q) error %q, want it to mention %q", b, err.Error(), want)
		}
	}
}
