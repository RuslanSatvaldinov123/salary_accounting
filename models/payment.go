package models

import "time"

type Payment struct {
	ID          int       `json:"id"`
	EmployeeID  int       `json:"employee_id"`
	PaymentDate time.Time `json:"payment_date"`
	Amount      float64   `json:"amount"`
	Method      string    `json:"method"` // bank_transfer|cash|card
}