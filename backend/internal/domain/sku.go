package domain

import (
	"fmt"
	"regexp"
	"strings"
)

// DefaultSKUPrefix inicia o SKU das peças sem grupo.
const DefaultSKUPrefix = "PRD"

var (
	skuPattern    = regexp.MustCompile(`^[A-Z0-9][A-Z0-9./_-]{0,29}$`)
	prefixPattern = regexp.MustCompile(`^[A-Z0-9]{2,5}$`)
)

// NormalizeSKU põe SKU ou prefixo na forma gravada: sem espaços nas pontas e em maiúsculas.
func NormalizeSKU(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

func ValidSKU(s string) bool { return skuPattern.MatchString(s) }

func ValidSKUPrefix(s string) bool { return prefixPattern.MatchString(s) }

// FormatSKU monta o SKU gerado, como FIL-0001.
func FormatSKU(prefix string, n int64) string { return fmt.Sprintf("%s-%04d", prefix, n) }
