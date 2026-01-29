// Package bank provides the Bank type for managing accounts.
package bank

import (
	"banking/account"
	"strings"
)

// Bank manages a collection of accounts.
type Bank struct {
	accounts []account.Account
}

// New creates a new empty Bank.
func New() *Bank {
	return &Bank{
		accounts: make([]account.Account, 0),
	}
}

// Add adds an account to the bank.
func (b *Bank) Add(acct account.Account) {
	b.accounts = append(b.accounts, acct)
}

// Accrue applies the interest rate to all accounts concurrently using goroutines.
// Each account's Accrue method is launched as a separate goroutine.
// A channel is used to collect the interest from each account.
// Returns the total interest accrued across all accounts.
func (b *Bank) Accrue(rate float64) float64 {
	// Create a buffered channel to receive interest from each goroutine
	ch := make(chan float64, len(b.accounts))

	// Launch a goroutine for each account
	for _, acct := range b.accounts {
		go func(a account.Account) {
			ch <- a.Accrue(rate)
		}(acct)
	}

	// Collect and sum the interest from all goroutines
	var totalInterest float64
	for range b.accounts {
		totalInterest += <-ch
	}

	return totalInterest
}

// String returns a string representation of all accounts in the bank.
func (b *Bank) String() string {
	var sb strings.Builder
	for _, acct := range b.accounts {
		sb.WriteString(acct.String())
		sb.WriteString("\n")
	}
	return sb.String()
}
