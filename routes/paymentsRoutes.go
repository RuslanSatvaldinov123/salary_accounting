package routes

import (
	"finalProject/handlers"

	"github.com/gofiber/fiber/v2"
)

func PaymentRoutes(app *fiber.App) {
	p := app.Group("/payments")

	p.Get("/", handlers.GetAllPayments)
	p.Get("/:id", handlers.GetPayment)
	p.Post("/", handlers.CreatePayment)
	p.Put("/:id", handlers.PutPayment)
	p.Patch("/:id", handlers.PatchPayment)
	p.Delete("/:id", handlers.DeletePayment)

	app.Get("/employees/:id/payments", handlers.GetEmployeePayments)
}