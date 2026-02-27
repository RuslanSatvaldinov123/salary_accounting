package services

import (
	"database/sql"
	"errors"
	"finalProject/database"
	"finalProject/models"
	"strings"
)

func GetAllDepartments() ([]models.Department , error) {
	rows , err := database.DB.Query(`SELECT id, name , floor FROM departments ORDER BY id DESC`)	
	if err != nil {
		return nil , err 
	}
	defer rows.Close()
	deps := []models.Department{}
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.ID , &d.Name , &d.Floor) ; err != nil {
			return nil , err 
		}
		deps = append(deps, d)
	} 
	if err := rows.Err(); err != nil {
		return nil , err 
	}
	return deps , nil 
}

func GetDepartment(id int) (models.Department , error ) {
	var department models.Department
	err := database.DB.QueryRow(
		"SELECT id , name , floor FROM departments WHERE id = $1", id,
	).Scan(&department.ID , &department.Name , &department.Floor)

	if err == sql.ErrNoRows {
		return models.Department{} , errors.New("department not found")
	}
	if err != nil {
		return models.Department{} , err 
	}
	return department , err 
}

func DeleteDepartment(id int) error {
	result , err := database.DB.Exec(
		"DELETE FROM departments WHERE id = $1" , id,
	)
	if err != nil {
		return errors.New("error")
	}
	rowsDeleted , err := result.RowsAffected()
	if err != nil {
		return err 
	}
	if rowsDeleted == 0{
		return errors.New("rows not found ")
	}
	return nil 
}

func UpdateDepartmentPUT(id int, dep models.Department) (models.Department, error) {
	dep.Name = strings.TrimSpace(dep.Name)
	if dep.Name == "" {
		return models.Department{}, errors.New("name is required")
	}
	if dep.Floor < 0 {
		return models.Department{}, errors.New("floor must be >= 0")
	}

	var updated models.Department
	err := database.DB.QueryRow(
		`UPDATE departments
		 SET name = $1, floor = $2
		 WHERE id = $3
		 RETURNING id, name, floor`,
		dep.Name, dep.Floor, id,
	).Scan(&updated.ID, &updated.Name, &updated.Floor)

	if err != nil {
		return models.Department{} , nil 
	}

	return updated, nil
}

func UpdateDepartment(id int , data map[string]interface{}) (models.Department , error) {
	dep , err := GetDepartment(id)
	if err != nil {
		return models.Department{} , err
	}
	if name , ok := data["name"].(string); ok {
		dep.Name = name 
	}
	if floor , ok := data["floor"].(float64);ok{
		dep.Floor = int(floor)
	}
	_ , err = database.DB.Exec(
		"UPDATE departments SET name = $1 , floor = $2 WHERE id = $3",
		dep .Name ,
		dep.Floor , 
		id,
	)
	if err != nil {
		return models.Department{} , err 
	}
	return dep , nil 
}

func CreateDepartment(dep models.Department) (models.Department, error) {
	err := database.DB.QueryRow("INSERT INTO departments (name , floor) VALUES ($1 , $2) RETURNING id" , dep.Name , dep.Floor ).Scan(&dep.ID)
	
	if err != nil {
		return models.Department{} , err  
	}
	
	return dep , nil 
} 
