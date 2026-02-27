package routes

import (
	"finalProject/handlers"

	"github.com/gofiber/fiber/v2"
)

func EmployeeProjectRoutes(app *fiber.App) {
	ep := app.Group("/employee-projects")

	ep.Post("/", handlers.AddEmployeeToProject)
	
	ep.Delete("/:employee_id/:project_id", handlers.DeleteEmployeeProject)

	app.Get("/employees/:id/projects", handlers.GetEmployeeProjects)
	app.Get("/projects/:id/employees", handlers.GetProjectEmployees)
}