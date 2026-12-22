package domain

import "math"

// MoneyCents é um valor monetário em centavos.
type MoneyCents = int64

const (
	// MaxMoneyCents limita valores para que cálculos nunca estourem int64.
	MaxMoneyCents MoneyCents = 10_000_000_000
	// MaxQuantity é a maior quantidade aceita em um item ou estoque.
	MaxQuantity   = 100_000
	quantityScale = 1000
)

// ValidQuantity informa se q cabe na faixa aceita e tem no máximo 3 casas decimais.
func ValidQuantity(q float64) bool {
	if math.IsNaN(q) || math.Abs(q) > MaxQuantity {
		return false
	}
	scaled := q * quantityScale
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}

// ItemTotal multiplica preço por quantidade usando apenas aritmética inteira,
// arredondando meio centavo para cima. Entradas devem ser não negativas e válidas.
func ItemTotal(unitPrice MoneyCents, quantity float64) MoneyCents {
	milli := int64(math.Round(quantity * quantityScale))
	return (unitPrice*milli + quantityScale/2) / quantityScale
}

// ValidMoney informa se v está entre zero e o máximo aceito.
func ValidMoney(v MoneyCents) bool { return v >= 0 && v <= MaxMoneyCents }
