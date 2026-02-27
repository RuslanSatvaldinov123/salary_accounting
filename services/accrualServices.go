package services

import (
	"database/sql"
	"errors"
	"strings"

	"finalProject/database"
	"finalProject/models"
)

func isValidAccrualType(tip string) bool {
	switch tip {
	case "salary", "bonus", "overtime", "other":
		return true
	default:
		return false
	}
}

// CREATE
func CreateAccrual(a models.Accrual) (models.Accrual, error) {
	if a.EmployeeID <= 0 {
		return models.Accrual{}, errors.New("employee_id is required")
	}
	if a.Amount <= 0 {
		return models.Accrual{}, errors.New("amount must be > 0")
	}

	a.Type = strings.TrimSpace(strings.ToLower(a.Type))
	if a.Type == "" {
		return models.Accrual{}, errors.New("type is required")
	}
	if !isValidAccrualType(a.Type) {
		return models.Accrual{}, errors.New("invalid type")
	}

	_, err := GetEmployee(a.EmployeeID)
	if err != nil {
		return models.Accrual{}, errors.New("employee not found")
	}

	var created models.Accrual
	err = database.DB.QueryRow(
		`INSERT INTO accruals (employee_id, amount, accrual_type)
		 VALUES ($1, $2, $3)
		 RETURNING id, employee_id, amount, accrual_type`,
		a.EmployeeID, a.Amount, a.Type,
	).Scan(&created.ID, &created.EmployeeID, &created.Amount, &created.Type)

	if err != nil {
		return models.Accrual{}, err
	}

	return created, nil
}


func GetAllAccruals(accrualType string) ([]models.Accrual, error) {
	query := `
		SELECT id, employee_id, amount, accrual_type
		FROM accruals
	`
	args := []interface{}{} ///хранит значения для подстановки 

	if accrualType != "" {
		query += " WHERE accrual_type = $1"
		args = append(args, accrualType)
	}


	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Accrual{}

	for rows.Next() {
		var a models.Accrual
		if err := rows.Scan(&a.ID, &a.EmployeeID, &a.Amount, &a.Type); err != nil {
			return nil, err
		}
		list = append(list, a)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func GetAccrual(id int) (models.Accrual, error) {
	var a models.Accrual
	err := database.DB.QueryRow(
		`SELECT id, employee_id, amount, accrual_type
		 FROM accruals
		 WHERE id = $1`,
		id,
	).Scan(&a.ID, &a.EmployeeID, &a.Amount, &a.Type)

	if err == sql.ErrNoRows {
		return models.Accrual{}, errors.New("accrual not found")
	}
	if err != nil {
		return models.Accrual{}, err
	}
	return a, nil
}


func GetAccrualsByEmployee(employeeID int) ([]models.Accrual, error) {

	_, err := GetEmployee(employeeID)
	if err != nil {
		return nil, errors.New("employee not found")
	}

	rows, err := database.DB.Query(
		`SELECT id, employee_id, amount, accrual_type
		 FROM accruals
		 WHERE employee_id = $1
		 ORDER BY id DESC`,
		employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Accrual{}
	for rows.Next() {
		var a models.Accrual
		if err := rows.Scan(&a.ID, &a.EmployeeID, &a.Amount, &a.Type); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}


func DeleteAccrual(id int) error {
	result, err := database.DB.Exec(
		`DELETE FROM accruals WHERE id = $1`,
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


func UpdateAccrualPUT(id int, a models.Accrual) (models.Accrual, error) {
	if a.EmployeeID <= 0 {
		return models.Accrual{}, errors.New("employee_id is required")
	}
	if a.Amount <= 0 {
		return models.Accrual{}, errors.New("amount must be > 0")
	}
	if a.Type == "" {
		return models.Accrual{}, errors.New("type is required")
	}
	if !isValidAccrualType(a.Type) {
		return models.Accrual{}, errors.New("invalid type")
	}

	_, err := GetEmployee(a.EmployeeID)
	if err != nil {
		return models.Accrual{}, errors.New("employee not found")
	}

	var updated models.Accrual
	err = database.DB.QueryRow(
		`UPDATE accruals
		 SET employee_id = $1, amount = $2, accrual_type = $3
		 WHERE id = $4
		 RETURNING id, employee_id, amount, accrual_type`,
		a.EmployeeID, a.Amount, a.Type, id,
	).Scan(&updated.ID, &updated.EmployeeID, &updated.Amount, &updated.Type)

	if err == sql.ErrNoRows {
		return models.Accrual{}, errors.New("accrual not found")
	}
	if err != nil {
		return models.Accrual{}, err
	}
	return updated, nil
}


func UpdateAccrual(id int, data map[string]interface{}) (models.Accrual, error) {
	accrual, err := GetAccrual(id)
	if err != nil {
		return models.Accrual{}, err
	}

	if empID, ok := data["employee_id"].(float64); ok {
		newID := int(empID)
		if newID <= 0 {
			return models.Accrual{}, errors.New("employee_id is required")
		}
		_, err := GetEmployee(newID)
		if err != nil {
			return models.Accrual{}, errors.New("employee not found")
		}
		accrual.EmployeeID = newID
	}

	if amount, ok := data["amount"].(float64); ok {
		if amount <= 0 {
			return models.Accrual{}, errors.New("amount must be > 0")
		}
		accrual.Amount = amount
	}

	if t, ok := data["type"].(string); ok {
		
		if t == "" {
			return models.Accrual{}, errors.New("type is required")
		}
		if !isValidAccrualType(t) {
			return models.Accrual{}, errors.New("invalid type")
		}
		accrual.Type = t
	}

	_, err = database.DB.Exec(
		`UPDATE accruals SET employee_id=$1, amount=$2, accrual_type=$3 WHERE id=$4`,
		accrual.EmployeeID, accrual.Amount, accrual.Type, id,
	)
	if err != nil {
		return models.Accrual{}, err
	}

	return accrual, nil
}