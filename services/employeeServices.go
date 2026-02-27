package services

import (
	"database/sql"
	"errors"
	"strings"

	"finalProject/database"
	"finalProject/models"
)

func departmentExists(departmentID int) (bool, error) {
	var id int
	err := database.DB.QueryRow(
		`SELECT id FROM departments WHERE id = $1`,
		departmentID,
	).Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// CREATE
func CreateEmployee(emp models.Employee) (models.Employee, error) {
	emp.Name = strings.TrimSpace(emp.Name)
	if emp.Name == "" {
		return models.Employee{}, errors.New("name is required")
	}
	if emp.DepartmentID <= 0 {
		return models.Employee{}, errors.New("department_id is required")
	}
	if emp.Salary <= 0 {
		return models.Employee{}, errors.New("salary must be > 0")
	}

	ok, err := departmentExists(emp.DepartmentID)
	if err != nil {
		return models.Employee{}, err
	}
	if !ok {
		return models.Employee{}, errors.New("department not found")
	}

	var created models.Employee
	err = database.DB.QueryRow(
		`INSERT INTO employees (name, department_id, salary)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, department_id, salary`,
		emp.Name, emp.DepartmentID, emp.Salary,
	).Scan(&created.ID, &created.Name, &created.DepartmentID, &created.Salary)

	if err != nil {
		return models.Employee{}, err
	}

	return created, nil
}

// GET ALL
func GetAllEmployees() ([]models.Employee, error) {
	rows, err := database.DB.Query(
		`SELECT id, name, department_id, salary
		 FROM employees
		 ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	emps := []models.Employee{}
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.DepartmentID, &e.Salary); err != nil {
			return nil, err
		}
		emps = append(emps, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return emps, nil
}

// GET BY ID
func GetEmployee(id int) (models.Employee, error) {
	var emp models.Employee
	err := database.DB.QueryRow(
		`SELECT id, name, department_id, salary
		 FROM employees
		 WHERE id = $1`,
		id,
	).Scan(&emp.ID, &emp.Name, &emp.DepartmentID, &emp.Salary)

	if err == sql.ErrNoRows {
		return models.Employee{}, errors.New("employee not found")
	}
	if err != nil {
		return models.Employee{}, err
	}

	return emp, nil
}

// DELETE
func DeleteEmployee(id int) error {
	result, err := database.DB.Exec(
		`DELETE FROM employees WHERE id = $1`,
		id,
	)
	if err != nil {
		return errors.New("error")
	}

	rowsDeleted, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsDeleted == 0 {
		return errors.New("rows not found")
	}
	return nil
}

// PUT (полная замена)
func UpdateEmployeePUT(id int, emp models.Employee) (models.Employee, error) {
	emp.Name = strings.TrimSpace(emp.Name)
	if emp.Name == "" {
		return models.Employee{}, errors.New("name is required")
	}
	if emp.DepartmentID <= 0 {
		return models.Employee{}, errors.New("department_id is required")
	}
	if emp.Salary <= 0 {
		return models.Employee{}, errors.New("salary must be > 0")
	}

	ok, err := departmentExists(emp.DepartmentID)
	if err != nil {
		return models.Employee{}, err
	}
	if !ok {
		return models.Employee{}, errors.New("department not found")
	}

	var updated models.Employee
	err = database.DB.QueryRow(
		`UPDATE employees
		 SET name = $1, department_id = $2, salary = $3
		 WHERE id = $4
		 RETURNING id, name, department_id, salary`,
		emp.Name, emp.DepartmentID, emp.Salary, id,
	).Scan(&updated.ID, &updated.Name, &updated.DepartmentID, &updated.Salary)

	if err == sql.ErrNoRows {
		return models.Employee{}, errors.New("employee not found")
	}
	if err != nil {
		return models.Employee{}, err
	}

	return updated, nil
}

// PATCH (частичное обновление)
func UpdateEmployee(id int, data map[string]interface{}) (models.Employee, error) {
	emp, err := GetEmployee(id)
	if err != nil {
		return models.Employee{}, err
	}

	if name, ok := data["name"].(string); ok {
		name = strings.TrimSpace(name)
		if name == "" {
			return models.Employee{}, errors.New("name is required")
		}
		emp.Name = name
	}

	if depID, ok := data["department_id"].(float64); ok {
		newDepID := int(depID)
		if newDepID <= 0 {
			return models.Employee{}, errors.New("department_id is required")
		}

		okDep, err := departmentExists(newDepID)
		if err != nil {
			return models.Employee{}, err
		}
		if !okDep {
			return models.Employee{}, errors.New("department not found")
		}

		emp.DepartmentID = newDepID
	}

	if salary, ok := data["salary"].(float64); ok {
		if salary <= 0 {
			return models.Employee{}, errors.New("salary must be > 0")
		}
		emp.Salary = salary
	}

	_, err = database.DB.Exec(
		`UPDATE employees SET name = $1, department_id = $2, salary = $3 WHERE id = $4`,
		emp.Name,
		emp.DepartmentID,
		emp.Salary,
		id,
	)
	if err != nil {
		return models.Employee{}, err
	}

	return emp, nil
}