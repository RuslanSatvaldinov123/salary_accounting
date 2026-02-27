package routes

import (
	"finalProject/handlers"

	"github.com/gofiber/fiber/v2"
)
func DepartmentRoutes(app *fiber.App) {
	deps := app.Group("/departments")
	deps.Get("/" , handlers.GetAllDepartments)
	deps.Post("/" , handlers.CreateDep)
	deps.Get("/:id" , handlers.GetDepartment)
	deps.Delete("/:id", handlers.DeleteDepartment)
	deps.Put("/:id" , handlers.PutDepartment)
	deps.Patch("/:id" , handlers.UpdateDep)
}
