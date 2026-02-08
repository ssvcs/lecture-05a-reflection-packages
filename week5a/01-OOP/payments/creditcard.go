package payments

import "fmt"

type CreditCard struct {
	CardNumber string
	HolderName string
	CVV        int
}

func (cc CreditCard) Pay(amount float64) error {
	// logic specific to banks/cards
	fmt.Printf("Charging $%.2f to Card: %s\n", amount, cc.CardNumber)
	return nil
}
