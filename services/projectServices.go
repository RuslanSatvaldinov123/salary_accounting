package services

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"finalProject/database"
	"finalProject/models"
)
func CreateProject(p models.Project) (models.Project, error) {
	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return models.Project{}, errors.New("name is required")
	}

	if p.Budget <= 0 {
		return models.Project{}, errors.New("budget must be > 0")
	}

	if p.StartDate.IsZero() {
		return models.Project{}, errors.New("start_date is required")
	}

	var created models.Project

	err := database.DB.QueryRow(
		`INSERT INTO projects (name, start_date, end_date, budget) VALUES ($1, $2, $3, $4) RETURNING id, name, start_date, end_date, budget`,
		p.Name,p.StartDate,
		p.EndDate,p.Budget,
	).Scan(
		&created.ID,&created.Name,&created.StartDate,&created.EndDate,&created.Budget,
	)

	if err != nil {
		return models.Project{}, err
	}

	return created, nil
}

func GetAllProjects() ([]models.Project, error) {
	rows, err := database.DB.Query(
		`SELECT id, name, start_date, end_date, budget
		 FROM projects
		 ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []models.Project{}

	for rows.Next() {
		var p models.Project
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.StartDate,
			&p.EndDate,
			&p.Budget,
		); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func GetProject(id int) (models.Project, error) {
	var p models.Project

	err := database.DB.QueryRow(
		`SELECT id, name, start_date, end_date, budget
		 FROM projects
		 WHERE id = $1`,
		id,
	).Scan(&p.ID,&p.Name,&p.StartDate,&p.EndDate,&p.Budget,)

	if err == sql.ErrNoRows {
		return models.Project{}, errors.New("project not found")
	}
	if err != nil {
		return models.Project{}, err
	}

	return p, nil
}

func DeleteProject(id int) error {
	result, err := database.DB.Exec(
		`DELETE FROM projects WHERE id = $1`,id,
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

func UpdateProjectPUT(id int, p models.Project) (models.Project, error) {
	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return models.Project{}, errors.New("name is required")
	}

	if p.Budget <= 0 {
		return models.Project{}, errors.New("budget must be > 0")
	}

	if p.StartDate.IsZero() {
		return models.Project{}, errors.New("start_date is required")
	}

	var updated models.Project

	err := database.DB.QueryRow(
		`UPDATE projects
		 SET name = $1,
		     start_date = $2,
		     end_date = $3,
		     budget = $4
		 WHERE id = $5
		 RETURNING id, name, start_date, end_date, budget`,
		p.Name,
		p.StartDate,
		p.EndDate,
		p.Budget,
		id,
	).Scan(
		&updated.ID,
		&updated.Name,
		&updated.StartDate,
		&updated.EndDate,
		&updated.Budget,
	)

	if err == sql.ErrNoRows {
		return models.Project{}, errors.New("project not found")
	}
	if err != nil {
		return models.Project{}, err
	}

	return updated, nil
}

func UpdateProject(id int, data map[string]interface{}) (models.Project, error) {

	project, err := GetProject(id)
	if err != nil {
		return models.Project{}, err
	}

	if name, ok := data["name"].(string); ok {
		name = strings.TrimSpace(name)
		if name == "" {
			return models.Project{}, errors.New("name is required")
		}
		project.Name = name
	}

	if budget, ok := data["budget"].(float64); ok {
		if budget <= 0 {
			return models.Project{}, errors.New("budget must be > 0")
		}
		project.Budget = budget
	}

	if startStr, ok := data["start_date"].(string); ok {
		t, err := time.Parse("2006-01-02", startStr)
		if err != nil {
			return models.Project{}, errors.New("invalid start_date format")
		}
		project.StartDate = t
	}

	if endStr, ok := data["end_date"].(string); ok {
		t, err := time.Parse("2006-01-02", endStr)
		if err != nil {
			return models.Project{}, errors.New("invalid end_date format")
		}
		project.EndDate = &t
	}

	_, err = database.DB.Exec(
		`UPDATE projects
		 SET name = $1,
		     start_date = $2,
		     end_date = $3,
		     budget = $4
		 WHERE id = $5`,
		project.Name,
		project.StartDate,
		project.EndDate,
		project.Budget,
		id,
	)

	if err != nil {
		return models.Project{}, err
	}

	return project, nil
}