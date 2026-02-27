package main

import (
	"finalProject/database"
	"finalProject/middleware"
	"finalProject/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()
	app := fiber.New()
	app.Use(middleware.Logger())
	routes.DepartmentRoutes(app)
	routes.EmployeeRoutes(app)
	routes.ProjectRoutes(app)
	routes.EmployeeProjectRoutes(app)
	routes.AccrualRoutes(app)
	routes.PaymentRoutes(app)
	app.Listen(":3000")
}