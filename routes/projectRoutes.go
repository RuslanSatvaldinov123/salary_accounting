package routes

import (
	"finalProject/handlers"

	"github.com/gofiber/fiber/v2"
)
func ProjectRoutes(app *fiber.App) {
	pr := app.Group("/projects")
	pr.Get("/" , handlers.GetAllProjects)
	pr.Post("/" , handlers.CreateProject)
	pr.Get("/:id" , handlers.GetProject)
	pr.Delete("/:id", handlers.DeleteProject)
	pr.Put("/:id" , handlers.PutProject)
	pr.Patch("/:id" , handlers.PatchProject)
}