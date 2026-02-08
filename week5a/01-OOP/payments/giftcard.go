package payments

import "fmt"

type GiftCard struct {
	Code    string
	Balance float64
}

func (gc GiftCard) Pay(amount float64) error {
	if gc.Balance < amount {
		return fmt.Errorf("insufficient balance on card %s", gc.Code)
	}
	gc.Balance -= amount
	fmt.Printf("🎁 Gift Card %s used. Remaining balance: $%.2f\n", gc.Code, gc.Balance)
	return nil
}
