// Package customer provides customer types for the banking application.
package customer

// Customer represents a bank customer.
type Customer struct {
	name string
}

// New creates a new Customer with the given name.
func New(name string) *Customer {
	return &Customer{name: name}
}

// String returns the customer's name.
func (c *Customer) String() string {
	return c.name
}
