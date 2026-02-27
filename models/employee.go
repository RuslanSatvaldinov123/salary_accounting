package models

type Employee struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	DepartmentID int     `json:"department_id"`
	Salary       float64 `json:"salary"`
}