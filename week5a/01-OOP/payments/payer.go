package payments

import "fmt"

// Payer is the interface that all payment methods must implement.
type Payer interface {
	Pay(amount float64) error
}

// Transaction handles the high-level logic regardless of payment type.
func ProcessTransaction(p Payer, amount float64) {
	fmt.Printf("Processing transaction of $%.2f...\n", amount)
	err := p.Pay(amount)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	fmt.Println("✅ Success!")
}
