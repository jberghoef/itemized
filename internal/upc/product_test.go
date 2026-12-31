package upc

import (
	"context"
	"net/http"
	"testing"
)

// Recorded Open Food Facts /api/v2/product responses (fields trimmed to what
// the client reads), captured 2026-12-07 from world.openfoodfacts.org.
const nutellaProduct = `{
	"status": 1,
	"product": {
		"code": "3017620422003",
		"product_name": "Nutella",
		"product_name_en": "Nutella",
		"product_name_nl": "Nutella",
		"brands": "Ferrero, Nutella",
		"generic_name": "Hazelnut And Cocoa Spread",
		"generic_name_en": "Hazelnut And Cocoa Spread",
		"generic_name_nl": "Hazelnootpasta",
		"quantity": "400 g e",
		"product_type": "food"
	}
}`

const hagelslagProduct = `{
	"status": 1,
	"product": {
		"code": "8710496979125",
		"product_name": "Chocoladehagel puur",
		"product_name_en": "Chocoladehagel puur",
		"product_name_nl": "Chocoladehagel puur",
		"brands": "De Ruijter",
		"generic_name": "Hagelslag",
		"generic_name_nl": "Hagelslag",
		"quantity": "390unknown",
		"product_type": "food"
	}
}`

// Recorded Open Food Facts /api/v2/product response for 8718796106081
// (Albert Heijn eggs, quantity "15 x"), captured 2026-12-31 from
// world.openfoodfacts.org, fields trimmed to what the client reads.
const eggsProduct = `{
	"status": 1,
	"product": {
		"code": "8718796106081",
		"product_name": "Vrije uitloop eieren M",
		"product_name_en": "Ah eggs uitloop",
		"product_name_nl": "Vrije uitloop eieren M",
		"brands": "Albert Heijn",
		"quantity": "15 x",
		"categories": "Kippeneieren, Verse eieren",
		"product_type": "food"
	}
}`

const ahMilkProduct = `{
	"status": 1,
	"product": {
		"code": "8710400003601",
		"product_name": "Verse Halfvolle Melk",
		"product_name_en": "AH Halfvolle melk",
		"product_name_nl": "Verse Halfvolle Melk",
		"brands": "Albert Heijn",
		"generic_name": "",
		"quantity": "1 l",
		"categories": "Halfvolle melken, en:Halfvolle melk, en:Melk, en:Zuivel, en:eieren",
		"product_type": "food"
	}
}`

func lookupClientWith(t *testing.T, payload string) *Client {
	t.Helper()
	return &Client{
		BaseURL: "https://off.test",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return jsonResponse(payload), nil
			}),
		},
	}
}

func floatPtrEq(t *testing.T, got *float64, want float64) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("quantity_value = %v, want %v", got, want)
	}
}

func TestLookupNutellaCleanFields(t *testing.T) {
	client := lookupClientWith(t, nutellaProduct)
	res, err := client.Lookup(context.Background(), "3017620422003")
	if err != nil || res == nil {
		t.Fatalf("Lookup: res=%+v err=%v", res, err)
	}
	if res.Title != "Nutella" {
		t.Errorf("title = %q, want %q (brand must not be repeated)", res.Title, "Nutella")
	}
	if res.Brand != "Ferrero" || res.Name != "Nutella" {
		t.Errorf("brand=%q name=%q, want Ferrero/Nutella", res.Brand, res.Name)
	}
	if res.Measurement != "400 g e" {
		t.Errorf("measurement = %q, want raw %q", res.Measurement, "400 g e")
	}
	floatPtrEq(t, res.QuantityValue, 400)
	if res.QuantityUnit != "g" {
		t.Errorf("quantity_unit = %q, want %q", res.QuantityUnit, "g")
	}
	if res.Description != "Hazelnootpasta" {
		t.Errorf("description = %q, want Dutch generic name %q", res.Description, "Hazelnootpasta")
	}
	if res.Source != "OpenFoodFacts" {
		t.Errorf("source = %q, want OpenFoodFacts", res.Source)
	}
}

func TestLookupHagelslagUnknownUnitLeftEmpty(t *testing.T) {
	client := lookupClientWith(t, hagelslagProduct)
	res, err := client.Lookup(context.Background(), "8710496979125")
	if err != nil || res == nil {
		t.Fatalf("Lookup: res=%+v err=%v", res, err)
	}
	floatPtrEq(t, res.QuantityValue, 390)
	if res.QuantityUnit != "" {
		t.Errorf("quantity_unit = %q, want empty for unknown unit", res.QuantityUnit)
	}
	if res.Measurement != "390unknown" {
		t.Errorf("measurement = %q, want raw %q", res.Measurement, "390unknown")
	}
	if res.Title != "De Ruijter Chocoladehagel puur" {
		t.Errorf("title = %q", res.Title)
	}
}

func TestLookupEggsCountQuantity(t *testing.T) {
	client := lookupClientWith(t, eggsProduct)
	res, err := client.Lookup(context.Background(), "8718796106081")
	if err != nil || res == nil {
		t.Fatalf("Lookup: res=%+v err=%v", res, err)
	}
	floatPtrEq(t, res.QuantityValue, 15)
	if res.QuantityUnit != "ct" {
		t.Errorf("quantity_unit = %q, want %q for a count like %q", res.QuantityUnit, "ct", "15 x")
	}
	if res.Measurement != "15 x" {
		t.Errorf("measurement = %q, want raw %q", res.Measurement, "15 x")
	}
}

func TestLookupAHMilkStripsLanguagePrefixes(t *testing.T) {
	client := lookupClientWith(t, ahMilkProduct)
	res, err := client.Lookup(context.Background(), "8710400003601")
	if err != nil || res == nil {
		t.Fatalf("Lookup: res=%+v err=%v", res, err)
	}
	if res.Name != "Verse Halfvolle Melk" {
		t.Errorf("name = %q, want Dutch product name", res.Name)
	}
	if res.Title != "Albert Heijn Verse Halfvolle Melk" {
		t.Errorf("title = %q", res.Title)
	}
	wantDesc := "Halfvolle melken, Halfvolle melk, Melk, Zuivel, eieren"
	if res.Description != wantDesc {
		t.Errorf("description = %q, want %q", res.Description, wantDesc)
	}
	floatPtrEq(t, res.QuantityValue, 1)
	if res.QuantityUnit != "l" {
		t.Errorf("quantity_unit = %q, want l", res.QuantityUnit)
	}
}

func TestLookupPrefersDutchThenGeneralThenEnglish(t *testing.T) {
	client := lookupClientWith(t, `{
		"status": 1,
		"product": {
			"product_name": "English name",
			"product_name_nl": "Nederlandse naam",
			"product_name_en": "English name",
			"brands": "Hof",
			"product_type": "food"
		}
	}`)
	res, err := client.Lookup(context.Background(), "4001234567890")
	if err != nil || res == nil {
		t.Fatalf("Lookup: res=%+v err=%v", res, err)
	}
	if res.Name != "Nederlandse naam" || res.Title != "Hof Nederlandse naam" {
		t.Fatalf("auto language: name=%q title=%q, want Dutch", res.Name, res.Title)
	}

	// Explicit English still wins for an English caller (app behaviour).
	resEN, err := client.LookupWithLanguage(context.Background(), "4001234567890", "en")
	if err != nil || resEN == nil || resEN.Name != "English name" {
		t.Fatalf("en lookup: %+v err=%v", resEN, err)
	}

	// No Dutch field: fall back to the general name, then English.
	client2 := lookupClientWith(t, `{
		"status": 1,
		"product": {
			"product_name": "General name",
			"product_name_en": "English name",
			"product_type": "food"
		}
	}`)
	res2, err := client2.Lookup(context.Background(), "4001234567890")
	if err != nil || res2 == nil || res2.Name != "General name" {
		t.Fatalf("general fallback: %+v err=%v", res2, err)
	}
	client3 := lookupClientWith(t, `{
		"status": 1,
		"product": {
			"product_name_en": "English name",
			"product_type": "food"
		}
	}`)
	res3, err := client3.Lookup(context.Background(), "4001234567890")
	if err != nil || res3 == nil || res3.Name != "English name" {
		t.Fatalf("english fallback: %+v err=%v", res3, err)
	}
}

func TestParseQuantity(t *testing.T) {
	cases := []struct {
		in       string
		wantVal  float64 // NaN means "no value"
		wantUnit string
	}{
		{"400 g e", 400, "g"},
		{"390unknown", 390, ""},
		{"1 l", 1, "l"},
		{"1.5 L", 1.5, "l"},
		{"1,5 l", 1.5, "l"},
		{"355g", 355, "g"},
		{"600 gram", 600, "g"},
		{"16 oz", 16, "oz"},
		{"2 stuks", 2, "ct"},
		{"15 x", 15, "ct"},     // count marker
		{"15 stuks", 15, "ct"}, // Dutch count
		{"15 st", 15, "ct"},    // Dutch count abbreviation
		{"15 pieces", 15, "ct"},
		{"15 pcs", 15, "ct"},
		{"1000 ml", 1000, "ml"},
		{"6 x 330 ml", 0, ""}, // multipack: no value, unit not guessed
		{"8 x 200 g", 0, ""},  // multipack with weight: still no value
		{"", 0, ""},
		{"unknown", 0, ""},
	}
	for _, c := range cases {
		v, u := parseQuantity(c.in)
		if c.wantVal == 0 && c.in != "" && v != nil {
			t.Errorf("parseQuantity(%q) value = %v, want none", c.in, *v)
			continue
		}
		if c.wantVal != 0 {
			if v == nil || *v != c.wantVal {
				t.Errorf("parseQuantity(%q) value = %v, want %v", c.in, v, c.wantVal)
			}
		}
		if u != c.wantUnit {
			t.Errorf("parseQuantity(%q) unit = %q, want %q", c.in, u, c.wantUnit)
		}
	}
}

func TestBrandContainedIn(t *testing.T) {
	if !brandContainedIn("Ferrero, Nutella", "Nutella") {
		t.Error("expected Nutella brand token to be detected in name")
	}
	if brandContainedIn("Planters", "Whole Cashews") {
		t.Error("Planters must not be considered contained in Whole Cashews")
	}
}

func TestStripLangPrefixes(t *testing.T) {
	got := stripLangPrefixes("Halfvolle melken, en:Halfvolle melk, en:Melk, xx:Zuivel")
	want := "Halfvolle melken, Halfvolle melk, Melk, Zuivel"
	if got != want {
		t.Errorf("stripLangPrefixes = %q, want %q", got, want)
	}
}
