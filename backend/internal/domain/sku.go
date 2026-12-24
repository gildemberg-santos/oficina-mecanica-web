package domain

import (
	"fmt"
	"regexp"
	"strings"
)

var prefixPattern = regexp.MustCompile(`^[A-Z0-9]{2,5}$`)

// NormalizeSKU põe SKU ou prefixo na forma gravada: sem espaços nas pontas e em maiúsculas.
func NormalizeSKU(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

func ValidSKUPrefix(s string) bool { return prefixPattern.MatchString(s) }

// FormatSKU monta o SKU de uma peça a partir do código do grupo, como FIL-OLE-0001.
func FormatSKU(groupCode string, n int64) string { return fmt.Sprintf("%s-%04d", groupCode, n) }
