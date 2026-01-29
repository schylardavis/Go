package account

import "banking/customer"

// SavingAccount represents a savings account that accrues interest.
type SavingAccount struct {
	baseAccount
	interest float64
}

// NewSavingAccount creates a new SavingAccount with the given parameters.
func NewSavingAccount(number int, cust *customer.Customer, balance float64) *SavingAccount {
	return &SavingAccount{
		baseAccount: baseAccount{
			number:   number,
			customer: cust,
			balance:  balance,
		},
		interest: 0,
	}
}

// Accrue applies the interest rate to the account balance.
// The interest is added to both the running interest total and the balance.
// Returns the interest amount accrued.
func (a *SavingAccount) Accrue(rate float64) float64 {
	interestEarned := a.balance * rate
	a.interest += interestEarned
	a.balance += interestEarned
	return interestEarned
}
