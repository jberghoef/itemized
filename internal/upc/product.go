package upc

import (
	"regexp"
	"strconv"
	"strings"
)

// offProduct is the subset of Open Food Facts product fields Itemized reads.
type offProduct struct {
	ProductName string `json:"product_name"`
	Brands      string `json:"brands"`
	GenericName string `json:"generic_name"`
	Quantity    string `json:"quantity"`
	Categories  string `json:"categories"`
	ProductType string `json:"product_type"`
}

// localizedFieldKeys returns the Open Food Facts field keys to try in order for
// a localized text field: the caller's language, then Dutch, the unlocalized
// field, then English.
func localizedFieldKeys(field, normLang string) []string {
	keys := make([]string, 0, 6)
	add := func(k string) {
		for _, existing := range keys {
			if existing == k {
				return
			}
		}
		keys = append(keys, k)
	}
	for _, code := range openFoodFactsLangCandidates(normLang) {
		add(field + "_" + code)
	}
	add(field + "_nl")
	add(field)
	add(field + "_en")
	return keys
}

func firstLocalizedKey(raw map[string]any, keys []string) string {
	if raw == nil {
		return ""
	}
	for _, k := range keys {
		if s, ok := raw[k].(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				return s
			}
		}
	}
	return ""
}

// firstBrand returns the primary (first) brand of a comma-separated brands
// string such as "Ferrero, Nutella".
func firstBrand(brands string) string {
	for _, b := range strings.Split(brands, ",") {
		if b = strings.TrimSpace(b); b != "" {
			return b
		}
	}
	return ""
}

// brandContainedIn reports whether the brands string, or any individual brand
// token of at least 3 characters, already appears in name — so the title must
// not repeat it (e.g. brands "Ferrero, Nutella" with name "Nutella").
func brandContainedIn(brands, name string) bool {
	lowerName := strings.ToLower(name)
	if brands != "" && strings.Contains(lowerName, strings.ToLower(brands)) {
		return true
	}
	for _, b := range strings.Split(brands, ",") {
		if b = strings.TrimSpace(b); len(b) >= 3 && strings.Contains(lowerName, strings.ToLower(b)) {
			return true
		}
	}
	return false
}

var langPrefixRe = regexp.MustCompile(`(?i)^[a-z]{2,3}:`)

// stripLangPrefixes removes Open Food Facts language prefixes such as "en:"
// from comma-separated values like categories ("en:Milk, en:Dairy" becomes
// "Milk, Dairy").
func stripLangPrefixes(s string) string {
	parts := strings.Split(s, ",")
	for i, p := range parts {
		p = strings.TrimSpace(p)
		parts[i] = strings.TrimSpace(langPrefixRe.ReplaceAllString(p, ""))
	}
	return strings.TrimSpace(strings.Join(parts, ", "))
}

// quantityUnits maps lowercase Open Food Facts quantity units to the units
// create_product and create_variant accept (see domain.Valid*Units). "x" and
// "st" are count markers ("15 x", "15 st"), not units, but they clearly mean
// a piece count. Units with no mapping are left empty rather than guessed.
var quantityUnits = map[string]string{
	"mg": "mg", "g": "g", "gram": "g", "grams": "g",
	"kg": "kg",
	"oz": "oz", "ounce": "oz", "ounces": "oz",
	"lb": "lb", "lbs": "lb", "pound": "lb", "pounds": "lb",
	"ml": "ml",
	"l":  "l", "liter": "l", "litre": "l", "ltr": "l",
	"ct": "ct", "piece": "ct", "pieces": "ct", "pcs": "ct", "stuk": "ct", "stuks": "ct", "st": "ct", "x": "ct",
}

// parseQuantity splits an Open Food Facts quantity string ("400 g e",
// "390unknown", "1.5 L", "15 x") into a numeric value and a unit accepted by
// create_product/create_variant. The unit is empty when unknown. Count
// markers ("15 x", "15 stuks", "15 st", "15 pieces") map to "ct"; for a
// count, create_product/create_variant take count_value/count_unit. A value
// is only returned when the remainder is a plain unit or count marker:
// multipack strings like "6 x 330 ml" contain a second number and yield no
// value rather than a misleading one.
func parseQuantity(raw string) (value *float64, unit string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, ""
	}
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.' || s[i] == ',') {
		i++
	}
	numPart := s[:i]
	rest := strings.TrimSpace(s[i:])
	if rest != "" {
		for j := 0; j < len(rest); j++ {
			if rest[j] >= '0' && rest[j] <= '9' {
				return nil, ""
			}
		}
	}
	if numPart == "" || numPart == "." || numPart == "," {
		return nil, ""
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(numPart, ",", "."), 64)
	if err != nil {
		return nil, ""
	}
	unitPart := strings.ToLower(rest)
	// Drop a trailing estimated-sign marker ("400 g e").
	unitPart = strings.TrimSpace(strings.TrimSuffix(unitPart, "(e)"))
	unitPart = strings.TrimSpace(strings.TrimSuffix(unitPart, " e"))
	return &v, quantityUnits[unitPart]
}

// mapOffProduct maps a raw Open Food Facts product to LookupResult. It returns
// nil when the product carries neither a name nor a brand. normLang is the
// normalized caller language ("" for auto): names prefer that language, then
// Dutch, the unlocalized field, then English.
func mapOffProduct(rawProd map[string]any, prod offProduct, normLang, barcode, source string) *LookupResult {
	name := firstLocalizedKey(rawProd, localizedFieldKeys("product_name", normLang))
	if name == "" {
		name = strings.TrimSpace(prod.ProductName)
	}
	brands := strings.TrimSpace(prod.Brands)
	title := name
	if title == "" {
		title = brands
	} else if brands != "" && !brandContainedIn(brands, name) {
		title = brands + " " + name
	}
	if title == "" {
		return nil
	}

	desc := firstLocalizedKey(rawProd, localizedFieldKeys("generic_name", normLang))
	if desc == "" {
		desc = strings.TrimSpace(prod.GenericName)
	}
	if desc == "" {
		desc = stripLangPrefixes(prod.Categories)
	}

	quantityValue, quantityUnit := parseQuantity(prod.Quantity)

	return &LookupResult{
		Barcode:       barcode,
		Title:         title,
		Brand:         firstBrand(brands),
		Name:          name,
		Description:   desc,
		Measurement:   strings.TrimSpace(prod.Quantity),
		QuantityValue: quantityValue,
		QuantityUnit:  quantityUnit,
		Source:        source,
	}
}
