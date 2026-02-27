package handlers

import (
	"strconv"

	"finalProject/models"
	"finalProject/responses"
	"finalProject/services"

	"github.com/gofiber/fiber/v2"
)

func GetAllProjects(c *fiber.Ctx) error {
	projects, err := services.GetAllProjects()
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return c.JSON(projects)
}

func GetProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	project, err := services.GetProject(id)
	if err != nil {
		return responses.Error(c, 404, err.Error()) // "project not found"
	}

	return c.JSON(project)
}

func CreateProject(c *fiber.Ctx) error {
	var p models.Project
	if err := c.BodyParser(&p); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := services.CreateProject(p)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

func PutProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var p models.Project
	if err := c.BodyParser(&p); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateProjectPUT(id, p)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func PatchProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateProject(id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func DeleteProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	err = services.DeleteProject(id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}