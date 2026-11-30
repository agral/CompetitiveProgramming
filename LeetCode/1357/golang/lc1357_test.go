package lc1357

import "testing"

func Test_Cashier_Example1(t *testing.T) {
	customers := []struct {
		productIds    []int
		amounts       []int
		expectedTotal float64
	}{
		{[]int{1, 2}, []int{1, 2}, 500.0},
		{[]int{3, 7}, []int{10, 10}, 4000.0},
		{[]int{1, 2, 3, 4, 5, 6, 7}, []int{1, 1, 1, 1, 1, 1, 1}, 800.0}, // Note: 50% discount is applied.
		{[]int{4}, []int{10}, 4000.0},
		{[]int{7, 3}, []int{10, 10}, 4000.0},
		{[]int{7, 5, 3, 1, 6, 4, 2}, []int{10, 10, 10, 9, 9, 9, 7}, 7350.0}, // Note: 50% discount.
		{[]int{2, 3, 5}, []int{5, 3, 2}, 2500.0},
	}

	cashier := Constructor(
		3,
		50,
		[]int{1, 2, 3, 4, 5, 6, 7},
		[]int{100, 200, 300, 400, 300, 200, 100},
	)

	for i, customer := range customers {
		total := cashier.GetBill(customer.productIds, customer.amounts)
		if total != customer.expectedTotal {
			t.Errorf("Customer %d: got total %.2f, expected %.2f",
				i+1, total, customer.expectedTotal)
		}
	}
}
