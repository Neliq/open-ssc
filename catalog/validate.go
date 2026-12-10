package catalog

import (
	"fmt"
	"strings"
)

// ValidationError says which field of a product or category is wrong, so a
// form can show the message next to it.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, msg string) error { return &ValidationError{Field: field, Message: msg} }

// ValidBarcode reports whether code is an EAN-8 or EAN-13 with a correct
// check digit.
func ValidBarcode(code string) bool {
	if len(code) != 8 && len(code) != 13 {
		return false
	}
	sum := 0
	for i, r := range code {
		if r < '0' || r > '9' {
			return false
		}
		if i == len(code)-1 {
			break
		}
		d := int(r - '0')
		// Weights alternate 3,1 counting from the digit next to the check digit.
		if (len(code)-1-i)%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return (10-sum%10)%10 == int(code[len(code)-1]-'0')
}

// ValidateProduct checks a product's own fields against the categories that
// exist. Uniqueness (IDs, barcodes) is the store's job.
func ValidateProduct(p Product, categories []Category) error {
	if strings.TrimSpace(p.Name) == "" {
		return invalid("name", "Enter a name")
	}
	if len(p.Name) > 80 {
		return invalid("name", "Keep the name under 80 characters")
	}
	if len(p.Detail) > 120 {
		return invalid("detail", "Keep the detail under 120 characters")
	}
	if p.PriceCents < 1 || p.PriceCents > MaxPriceCents {
		return invalid("priceCents", fmt.Sprintf("Enter a price between $0.01 and $%d.%02d", MaxPriceCents/100, MaxPriceCents%100))
	}
	found := false
	for _, c := range categories {
		if c.ID == p.CategoryID {
			found = true
			break
		}
	}
	if !found {
		return invalid("categoryId", "Choose a category")
	}
	if p.Barcode != "" && !ValidBarcode(p.Barcode) {
		return invalid("barcode", "Enter an 8 or 13 digit EAN barcode, or leave it empty")
	}
	return nil
}
