package routes

import (
	"finalProject/handlers"

	"github.com/gofiber/fiber/v2"
)
func AccrualRoutes(app *fiber.App) {
	ac := app.Group("/accruals")

	ac.Get("/", handlers.GetAllAccruals)
	ac.Get("/:id", handlers.GetAccrual)
	ac.Post("/", handlers.CreateAccrual)
	ac.Put("/:id", handlers.PutAccrual)
	ac.Patch("/:id", handlers.PatchAccrual)
	ac.Delete("/:id", handlers.DeleteAccrual)

	//начисления по сотруднику 
	app.Get("/employees/:id/accruals", handlers.GetEmployeeAccruals)
}
