// Demonstration of OOP with interfaces.
package main

import (
	"05a-ReflectionFunctions/week5a/01-OOP/payments"
	"fmt"
)

func main() {
	// 1. traditional credit card
	myVisa := payments.CreditCard{
		CardNumber: "4111-2222-3333-4444",
		HolderName: "S. MacMini",
		CVV:        123,
	}

	// 2. PayPal
	myAccount := payments.PayPal{
		Email: "xxx360noscope@example.com",
	}

	// 3. crypto with a struct
	myBitcoin := payments.Crypto{
		WalletAddress: "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",
		Currency:      "BTC",
	}

	// 4. gift card - success
	birthdayCard := payments.GiftCard{
		Code:    "BDAY-2026-ROCK",
		Balance: 100.00,
	}

	// 5. gift card - error handling
	emptyCard := payments.GiftCard{
		Code:    "TRASH-001",
		Balance: 5.00,
	}

	// polymorphism - can use any payment type that satisfies:
	// Pay(float64) error signature
	checkoutLine := []payments.Payer{
		myVisa,
		myAccount,
		myBitcoin,
		birthdayCard,
		emptyCard,
	}

	fmt.Println("--- STARTING CHECKOUT PROCESS ---")
	for _, method := range checkoutLine {
		// pass different amounts to show the logic works dynamically
		payments.ProcessTransaction(method, 50.00)
		fmt.Println("--------------------------------")
	}
}
