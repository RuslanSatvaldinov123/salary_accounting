package handlers

import (
	"strconv"

	"finalProject/models"
	"finalProject/responses"
	"finalProject/services"

	"github.com/gofiber/fiber/v2"
)

func GetAllEmployees(c *fiber.Ctx) error {
	emps, err := services.GetAllEmployees()
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return c.JSON(emps)
}

func GetEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	emp, err := services.GetEmployee(id)
	if err != nil {
		// у тебя в сервисе текст "employee not found"
		return responses.Error(c, 404, err.Error())
	}

	return c.JSON(emp)
}

func CreateEmployee(c *fiber.Ctx) error {
	var emp models.Employee
	if err := c.BodyParser(&emp); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := services.CreateEmployee(emp)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.Status(200).JSON(created)
}

func PutEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var emp models.Employee
	if err := c.BodyParser(&emp); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateEmployeePUT(id, emp)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func PatchEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateEmployee(id, data)
	if err != nil {
		return responses.Error(c , 505 , "invalid service")
	}

	return c.JSON(updated)
}

func DeleteEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	err = services.DeleteEmployee(id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}