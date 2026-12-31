package upc

import (
	"fmt"
	"strings"
)

// validBarcodeLengths are the GS1 retail barcode lengths: EAN-8, UPC-A,
// EAN-13 and GTIN-14.
var validBarcodeLengths = map[int]bool{8: true, 12: true, 13: true, 14: true}

// ValidateBarcode reports whether s is a structurally valid retail barcode
// (EAN-8, UPC-A, EAN-13 or GTIN-14): digits only, a supported length, and a
// correct GS1 check digit. Leading zeros are significant: the check runs on the
// string, never on a parsed integer, so "049000006346" stays a valid UPC-A.
// Returns nil when valid, otherwise an error describing the problem.
func ValidateBarcode(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return fmt.Errorf("barcode is empty")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return fmt.Errorf("barcode must contain only digits")
		}
	}
	if !validBarcodeLengths[len(s)] {
		return fmt.Errorf("barcode must be 8, 12, 13 or 14 digits (EAN-8, UPC-A, EAN-13 or GTIN-14), got %d", len(s))
	}
	if !validCheckDigit(s) {
		return fmt.Errorf("barcode check digit is invalid")
	}
	return nil
}

// IsInStoreBarcode reports whether s is a shop-assigned in-store barcode
// rather than a GS1-assigned one: 13-digit codes starting with 20-29 and
// 12-digit UPC-A codes starting with 2 (used e.g. on weighed products). The
// same code can mean a different product in every shop, so Open Food Facts
// cannot resolve it. Non-digit input is never in-store; callers that need the
// check digit verified use ValidateBarcode first, so a code with an invalid
// check digit stays an "invalid barcode".
func IsInStoreBarcode(s string) bool {
	s = strings.TrimSpace(s)
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	switch len(s) {
	case 13:
		return s[0] == '2' && s[1] >= '0' && s[1] <= '9'
	case 12:
		return s[0] == '2'
	}
	return false
}

// validCheckDigit verifies the GS1 modulo-10 check digit: starting from the
// rightmost data digit, weights alternate 3, 1, 3, ... and the check digit
// makes the weighted sum a multiple of 10.
func validCheckDigit(s string) bool {
	sum := 0
	weight := 3
	for i := len(s) - 2; i >= 0; i-- {
		sum += int(s[i]-'0') * weight
		if weight == 3 {
			weight = 1
		} else {
			weight = 3
		}
	}
	check := (10 - sum%10) % 10
	return int(s[len(s)-1]-'0') == check
}
