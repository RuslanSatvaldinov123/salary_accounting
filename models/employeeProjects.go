package models

type EmployeeProject struct {
	EmployeeID int    `json:"employee_id"`
	ProjectID  int    `json:"project_id"`
	Role       string `json:"role"`
}