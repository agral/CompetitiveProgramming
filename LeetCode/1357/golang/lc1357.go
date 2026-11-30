package lc1357

// Subjective level: easy+, but the problem is so poorly thought out
// (the mismatch between float64 and int, 1-indexed arrays, etc.) that it's subjectively not worth solving.
// Solved on: 2026-11-30

// Summary runtime complexity: O(n)
// Summary aux space: O(n)

type Cashier struct {
	numClientsServed int
	n                int
	discount         float64
	pidToPrice       map[int]float64
}

// Runtime complexity: O(n) (slice assignment is O(1), no copying involved).
// Auxiliary space: O(n) (for holding the map of product's ID to its price)
func Constructor(n int, discount int, products []int, prices []int) Cashier {
	pidToPrice := make(map[int]float64)
	L := len(products) // ==len(prices) guaranteed.
	for i := range L {
		pidToPrice[products[i]] = float64(prices[i])
	}
	return Cashier{0, n, float64(discount), pidToPrice}
}

// Runtime complexity: O(n) (have to perform |product| multiplications & sum that)
// Auxiliary space: O(1)
// NOTE: the args should have been called `products` & `amounts`,
// but it's literally that in the problem statement. Leaving as is - it's mandatory API.
func (c *Cashier) GetBill(product []int, amount []int) float64 {
	// Bump up the count of customers served:
	c.numClientsServed += 1

	// Calculate the total amount due:
	total := float64(0)
	L := len(product) // == len(amount) guaranteed.
	for i := range L {
		total += float64(amount[i]) * c.pidToPrice[product[i]]
	}

	// Apply the discount, if eligible:
	if c.numClientsServed%c.n == 0 { // are you the nth-multiple-of-n customer?
		total *= ((100.0 - c.discount) / 100.0)
	}

	return total
}
