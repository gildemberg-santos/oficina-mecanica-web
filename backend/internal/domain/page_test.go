package domain

import (
	"slices"
	"testing"
)

func TestPaginate(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	for _, c := range []struct {
		page Page
		want []int
	}{
		{Page{}, items},
		{Page{1, 2}, []int{1, 2}},
		{Page{3, 2}, []int{5}},
		{Page{4, 2}, []int{}},
	} {
		if got := Paginate(items, c.page); !slices.Equal(got.Items, c.want) || got.Total != 5 {
			t.Errorf("%+v = %+v, want %v", c.page, got, c.want)
		}
	}
}
