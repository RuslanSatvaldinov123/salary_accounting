package models

type Accrual struct {
	ID         int     `json:"id"`
	EmployeeID int     `json:"employee_id"`
	Amount     float64 `json:"amount"`
	Type       string  `json:"type"` // salarybonusovertimeother
}
