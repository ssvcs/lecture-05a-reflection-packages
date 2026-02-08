package payments

import (
	"errors"
	"fmt"
)

type PayPal struct {
	Email string
}

func (pp PayPal) Pay(amount float64) error {
	if pp.Email == "" {
		return errors.New("invalid paypal email")
	}
	// logic specific to PayPal API
	fmt.Printf("Redirecting %s to PayPal for $%.2f payment...\n", pp.Email, amount)
	return nil
}
