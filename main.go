package main

import (
	"banking/account"
	"banking/bank"
	"banking/customer"
	"fmt"
)

func main() {
	b := bank.New()

	ann := customer.New("ann")
	bob := customer.New("bob")

	b.Add(account.NewCheckingAccount(1, ann, 100.00))
	b.Add(account.NewSavingAccount(2, ann, 200.00))
	b.Add(account.NewSavingAccount(3, bob, 150.00))

	totalInterest := b.Accrue(0.02)

	fmt.Print(b)
	fmt.Printf("Total Interest: %.2f\n", totalInterest)
}
