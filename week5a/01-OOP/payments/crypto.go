package payments

import "fmt"

type Crypto struct {
	WalletAddress string
	Currency      string // e.g., "BTC" or "ETH"
}

func (c Crypto) Pay(amount float64) error {
	fmt.Printf("⛓️  Verifying %s blockchain for %s... Sent $%.2f\n", c.Currency, c.WalletAddress, amount)
	return nil
}
