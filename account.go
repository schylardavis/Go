// Package account provides account types for the banking application.
package account

import (
	"banking/customer"
	"fmt"
)

// Account defines the interface for all account types.
type Account interface {
	Balance() float64
	Accrue(rate float64) float64
	Deposit(amount float64)
	Withdraw(amount float64)
	String() string
}

// baseAccount contains common fields and methods for all account types.
// It is embedded by concrete account types.
type baseAccount struct {
	number   int
	customer *customer.Customer
	balance  float64
}

// Balance returns the current account balance.
func (a *baseAccount) Balance() float64 {
	return a.balance
}

// Deposit adds the given amount to the account balance.
func (a *baseAccount) Deposit(amount float64) {
	a.balance += amount
}

// Withdraw subtracts the given amount from the account balance.
func (a *baseAccount) Withdraw(amount float64) {
	a.balance -= amount
}

// String returns a string representation of the account.
func (a *baseAccount) String() string {
	return fmt.Sprintf("%d: %s: %.2f", a.number, a.customer, a.balance)
}
