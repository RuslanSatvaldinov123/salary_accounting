package services

import (
	"database/sql"
	"errors"
	"strings"

	"finalProject/database"
	"finalProject/models"
)

func employeeExists(id int) (bool, error) { ///функция для валидации 
	var x int
	err := database.DB.QueryRow(`SELECT id FROM employees WHERE id=$1`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func projectExists(id int) (bool, error) {
	var x int
	err := database.DB.QueryRow(`SELECT id FROM projects WHERE id=$1`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func AddEmployeeToProject(ep models.EmployeeProject) (models.EmployeeProject, error) {
	if ep.EmployeeID <= 0 {
		return models.EmployeeProject{}, errors.New("employee_id is required")
	}
	if ep.ProjectID <= 0 {
		return models.EmployeeProject{}, errors.New("project_id is required")
	}

	ep.Role = strings.TrimSpace(ep.Role)
	if ep.Role == "" {
		ep.Role = "employee"
	}

	okEmp, err := employeeExists(ep.EmployeeID)
	if err != nil {
		return models.EmployeeProject{}, err
	}
	if !okEmp {
		return models.EmployeeProject{}, errors.New("employee not found")
	}

	okProj, err := projectExists(ep.ProjectID)
	if err != nil {
		return models.EmployeeProject{}, err
	}
	if !okProj {
		return models.EmployeeProject{}, errors.New("project not found")
	}

	_, err = database.DB.Exec(
		`INSERT INTO employee_projects (employee_id, project_id, role)
		 VALUES ($1, $2, $3)`,
		ep.EmployeeID, ep.ProjectID, ep.Role,
	)
	if err != nil {
		return models.EmployeeProject{}, err
	}

	return ep, nil
}

func GetProjectsByEmployee(employeeID int) ([]models.EmployeeProject, error) {
	rows, err := database.DB.Query(
		`SELECT employee_id, project_id, role
		 FROM employee_projects
		 WHERE employee_id = $1
		 ORDER BY project_id DESC`,
		employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.EmployeeProject{} 
	for rows.Next() {
		var ep models.EmployeeProject
		if err := rows.Scan(&ep.EmployeeID , &ep.ProjectID , &ep.Role) ; err != nil {
			return nil , err 
		}
		list = 	append(list, ep)
	}
	if err := rows.Err(); err != nil {
		return nil , err 
	}
	return list, nil 
}

func GetEmployeesByProject(projectID int) ([]models.EmployeeProject, error) {
	rows, err := database.DB.Query(
		`SELECT employee_id, project_id, role
		 FROM employee_projects
		 WHERE project_id = $1
		 ORDER BY employee_id DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.EmployeeProject{}
	for rows.Next() {
		var ep models.EmployeeProject
		if err := rows.Scan(&ep.EmployeeID, &ep.ProjectID, &ep.Role); err != nil {
			return nil, err
		}
		list = append(list, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}



func RemoveEmployeeFromProject(employeeID, projectID int) error {
	res, err := database.DB.Exec(
		`DELETE FROM employee_projects WHERE employee_id = $1 AND project_id = $2`,
		employeeID, projectID,
	)
	if err != nil {
		return errors.New("error")
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("rows not found")
	}
	return nil
}

