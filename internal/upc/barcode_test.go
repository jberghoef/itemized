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

func TestIsInStoreBarcode(t *testing.T) {
	inStore := []string{
		"2000000000008", // EAN-13 starting with 20 (valid check digit)
		"2900000000001", // EAN-13 starting with 29
		"201234567899",  // UPC-A starting with 2
	}
	for _, b := range inStore {
		if err := ValidateBarcode(b); err != nil {
			t.Fatalf("fixture %q must be a valid barcode: %v", b, err)
		}
		if !IsInStoreBarcode(b) {
			t.Errorf("IsInStoreBarcode(%q) = false, want true", b)
		}
	}

	notInStore := []string{
		"96385074",       // EAN-8
		"049000006346",   // UPC-A starting with 0
		"80177173",       // EAN-8
		"3017620422003",  // EAN-13
		"1900000000002",  // EAN-13 starting with 19
		"8710400003601",  // EAN-13
		"03017620422003", // GTIN-14
		"2abcdefghijk",   // 12 chars starting with 2 but not digits
		"20xxxxxxxxxxx",  // 13 chars starting with 20 but not digits
	}
	for _, b := range notInStore {
		if IsInStoreBarcode(b) {
			t.Errorf("IsInStoreBarcode(%q) = true, want false", b)
		}
	}
}
