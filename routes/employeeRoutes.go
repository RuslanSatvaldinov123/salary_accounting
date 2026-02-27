package routes

import (
	"finalProject/handlers"

	"github.com/gofiber/fiber/v2"
)
func EmployeeRoutes(app *fiber.App) {
	emp := app.Group("/employees")
	emp.Post("/" , handlers.CreateEmployee)
	emp.Get("/" , handlers.GetAllEmployees)
	emp.Get("/:id" , handlers.GetEmployee)
	emp.Delete("/:id" , handlers.DeleteEmployee)	
	emp.Put("/:id" , handlers.PutEmployee)
	emp.Patch("/:id" , handlers.PatchEmployee)
}
