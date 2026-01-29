package account

import "banking/customer"

// CheckingAccount represents a checking account that does not accrue interest.
type CheckingAccount struct {
	baseAccount
}

// NewCheckingAccount creates a new CheckingAccount with the given parameters.
func NewCheckingAccount(number int, cust *customer.Customer, balance float64) *CheckingAccount {
	return &CheckingAccount{
		baseAccount: baseAccount{
			number:   number,
			customer: cust,
			balance:  balance,
		},
	}
}

// Accrue does nothing for checking accounts as they don't earn interest.
// Returns 0.0 as no interest is accrued.
func (a *CheckingAccount) Accrue(rate float64) float64 {
	return 0.0
}
