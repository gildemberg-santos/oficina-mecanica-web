package domain

import "testing"

func TestItemTotal(t *testing.T) {
	cases := []struct {
		price int64
		qty   float64
		want  int64
	}{{5000, 2, 10000}, {100, 0.29, 29}, {333, 1.5, 500}, {1, 0.499, 0}, {MaxMoneyCents, 1, MaxMoneyCents}}
	for _, c := range cases {
		if got := ItemTotal(c.price, c.qty); got != c.want {
			t.Errorf("ItemTotal(%d, %v) = %d, want %d", c.price, c.qty, got, c.want)
		}
	}
}

func TestValidQuantityAndMoney(t *testing.T) {
	if !ValidQuantity(0.125) || ValidQuantity(0.0001) || ValidQuantity(MaxQuantity+1) {
		t.Error("unexpected quantity validation")
	}
	if ValidMoney(-1) || ValidMoney(MaxMoneyCents+1) || !ValidMoney(0) {
		t.Error("unexpected money validation")
	}
}

func TestTransitions(t *testing.T) {
	allowed := [][2]string{{StatusOpen, StatusInProgress}, {StatusInProgress, StatusWaiting}, {StatusWaiting, StatusReady}, {StatusReady, StatusDelivered}, {StatusOpen, StatusCancelled}}
	for _, c := range allowed {
		if !CanTransition(c[0], c[1]) {
			t.Errorf("%s -> %s should be allowed", c[0], c[1])
		}
	}
	denied := [][2]string{{StatusOpen, StatusDelivered}, {StatusDelivered, StatusCancelled}, {StatusCancelled, StatusOpen}}
	for _, c := range denied {
		if CanTransition(c[0], c[1]) {
			t.Errorf("%s -> %s should be denied", c[0], c[1])
		}
	}
}

func TestLowStock(t *testing.T) {
	if !(Product{StockQty: 2, MinStockQty: 2}).LowStock() || (Product{StockQty: 0}).LowStock() {
		t.Error("unexpected low stock rule")
	}
}

func TestAffectsResult(t *testing.T) {
	for _, c := range CashCategories {
		if want := c != "Aporte" && c != "Retirada"; AffectsResult(c) != want {
			t.Errorf("AffectsResult(%q) = %v", c, !want)
		}
	}
}

func TestCardFee(t *testing.T) {
	fees := CardFees{CreditBps: 349, DebitBps: 150}
	for _, c := range []struct {
		method       string
		amount, want MoneyCents
	}{{"credito", 10000, 349}, {"debito", 333, 5}, {"credito", 1, 0}, {"pix", 10000, 0}, {"credito", MaxMoneyCents, 349_000_000}} {
		if got := fees.Fee(c.method, c.amount); got != c.want {
			t.Errorf("%s %d = %d, want %d", c.method, c.amount, got, c.want)
		}
	}
}
