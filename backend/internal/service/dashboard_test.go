package service

import (
	"testing"
	"time"
)

func TestPeriodsUseFortaleza(t *testing.T) {
	// 01:00 UTC de segunda ainda é domingo, dia anterior, em Fortaleza.
	day, week, month := periods(time.Date(2026, 6, 1, 1, 0, 0, 0, time.UTC))
	if day.Format(time.DateOnly) != "2026-05-31" || week.Format(time.DateOnly) != "2026-05-25" || month.Format(time.DateOnly) != "2026-05-01" {
		t.Fatalf("got %s %s %s", day, week, month)
	}
}
