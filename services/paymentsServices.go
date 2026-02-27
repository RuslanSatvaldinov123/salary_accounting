package services

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"finalProject/database"
	"finalProject/models"
)

func isValidPaymentMethod(m string) bool {
	switch m {
	case "bank_transfer", "cash", "card":
		return true
	default:
		return false
	}
}

// CREATE
func CreatePayment(p models.Payment) (models.Payment, error) {
	if p.EmployeeID <= 0 {
		return models.Payment{}, errors.New("employee_id is required")
	}
	if p.Amount <= 0 {
		return models.Payment{}, errors.New("amount must be > 0")
	}
	if p.PaymentDate.IsZero() {
		return models.Payment{}, errors.New("payment_date is required")
	}

	p.Method = strings.TrimSpace(strings.ToLower(p.Method))
	if p.Method == "" {
		return models.Payment{}, errors.New("method is required")
	}
	if !isValidPaymentMethod(p.Method) {
		return models.Payment{}, errors.New("invalid method")
	}

	// employee должен существовать
	_, err := GetEmployee(p.EmployeeID)
	if err != nil {
		return models.Payment{}, errors.New("employee not found")
	}

	var created models.Payment
	err = database.DB.QueryRow(
		`INSERT INTO payments (employee_id, payment_date, amount, method)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, employee_id, payment_date, amount, method`,
		p.EmployeeID, p.PaymentDate, p.Amount, p.Method,
	).Scan(&created.ID, &created.EmployeeID, &created.PaymentDate, &created.Amount, &created.Method)

	if err != nil {
		return models.Payment{}, err
	}

	return created, nil
}

func GetAllPayments(method string) ([]models.Payment, error) {

	query := `
		SELECT id, employee_id, payment_date, amount, method
		FROM payments
	`
	args := []interface{}{}

	if method != "" {
		query += " WHERE method = $1"
		args = append(args, method)
	}

	query += " ORDER BY id DESC"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Payment{}

	for rows.Next() {
		var p models.Payment
		if err := rows.Scan(&p.ID, &p.EmployeeID, &p.PaymentDate, &p.Amount, &p.Method); err != nil {
			return nil, err
		}
		list = append(list, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// GET BY ID
func GetPayment(id int) (models.Payment, error) {
	var p models.Payment
	err := database.DB.QueryRow(
		`SELECT id, employee_id, payment_date, amount, method
		 FROM payments
		 WHERE id = $1`,
		id,
	).Scan(&p.ID, &p.EmployeeID, &p.PaymentDate, &p.Amount, &p.Method)

	if err == sql.ErrNoRows {
		return models.Payment{}, errors.New("payment not found")
	}
	if err != nil {
		return models.Payment{}, err
	}

	return p, nil
}

// GET BY EMPLOYEE
func GetPaymentsByEmployee(employeeID int) ([]models.Payment, error) {
	_, err := GetEmployee(employeeID)
	if err != nil {
		return nil, errors.New("employee not found")
	}

	rows, err := database.DB.Query(
		`SELECT id, employee_id, payment_date, amount, method
		 FROM payments
		 WHERE employee_id = $1
		 ORDER BY id DESC`,
		employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Payment{}
	for rows.Next() {
		var p models.Payment
		if err := rows.Scan(&p.ID, &p.EmployeeID, &p.PaymentDate, &p.Amount, &p.Method); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// DELETE
func DeletePayment(id int) error {
	result, err := database.DB.Exec(
		`DELETE FROM payments WHERE id = $1`,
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
func UpdatePaymentPUT(id int, p models.Payment) (models.Payment, error) {
	if p.EmployeeID <= 0 {
		return models.Payment{}, errors.New("employee_id is required")
	}
	if p.Amount <= 0 {
		return models.Payment{}, errors.New("amount must be > 0")
	}
	if p.PaymentDate.IsZero() {
		return models.Payment{}, errors.New("payment_date is required")
	}

	p.Method = strings.TrimSpace(strings.ToLower(p.Method))
	if p.Method == "" {
		return models.Payment{}, errors.New("method is required")
	}
	if !isValidPaymentMethod(p.Method) {
		return models.Payment{}, errors.New("invalid method")
	}

	_, err := GetEmployee(p.EmployeeID)
	if err != nil {
		return models.Payment{}, errors.New("employee not found")
	}

	var updated models.Payment
	err = database.DB.QueryRow(
		`UPDATE payments
		 SET employee_id = $1, payment_date = $2, amount = $3, method = $4
		 WHERE id = $5
		 RETURNING id, employee_id, payment_date, amount, method`,
		p.EmployeeID, p.PaymentDate, p.Amount, p.Method, id,
	).Scan(&updated.ID, &updated.EmployeeID, &updated.PaymentDate, &updated.Amount, &updated.Method)

	if err == sql.ErrNoRows {
		return models.Payment{}, errors.New("payment not found")
	}
	if err != nil {
		return models.Payment{}, err
	}

	return updated, nil
}

// PATCH (частичное обновление)
func UpdatePayment(id int, data map[string]interface{}) (models.Payment, error) {
	payment, err := GetPayment(id)
	if err != nil {
		return models.Payment{}, err
	}

	if empID, ok := data["employee_id"].(float64); ok {
		newID := int(empID)
		if newID <= 0 {
			return models.Payment{}, errors.New("employee_id is required")
		}
		_, err := GetEmployee(newID)
		if err != nil {
			return models.Payment{}, errors.New("employee not found")
		}
		payment.EmployeeID = newID
	}

	if amount, ok := data["amount"].(float64); ok {
		if amount <= 0 {
			return models.Payment{}, errors.New("amount must be > 0")
		}
		payment.Amount = amount
	}

	if method, ok := data["method"].(string); ok {
		method = strings.TrimSpace(strings.ToLower(method))
		if method == "" {
			return models.Payment{}, errors.New("method is required")
		}
		if !isValidPaymentMethod(method) {
			return models.Payment{}, errors.New("invalid method")
		}
		payment.Method = method
	}

	// payment_date в PATCH принимаем строкой yyyy-mm-dd
	if dateStr, ok := data["payment_date"].(string); ok {
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return models.Payment{}, errors.New("invalid payment_date format (use yyyy-mm-dd)")
		}
		payment.PaymentDate = t
	}

	_, err = database.DB.Exec(
		`UPDATE payments
		 SET employee_id=$1, payment_date=$2, amount=$3, method=$4
		 WHERE id=$5`,
		payment.EmployeeID, payment.PaymentDate, payment.Amount, payment.Method, id,
	)
	if err != nil {
		return models.Payment{}, err
	}

	return payment, nil
}