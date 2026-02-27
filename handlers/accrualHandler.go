package handlers

import (
	"strconv"

	"finalProject/models"
	"finalProject/responses"
	"finalProject/services"

	"github.com/gofiber/fiber/v2"
)

func GetAllAccruals(c *fiber.Ctx) error {
    accrualType := c.Query("type") // 

	list, err := services.GetAllAccruals(accrualType)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return c.JSON(list)
}

func GetAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	a, err := services.GetAccrual(id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return c.JSON(a)
}

func GetEmployeeAccruals(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	list, err := services.GetAccrualsByEmployee(id)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return c.JSON(list)
}

func CreateAccrual(c *fiber.Ctx) error {
	var a models.Accrual
	if err := c.BodyParser(&a); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := services.CreateAccrual(a)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

func PutAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var a models.Accrual
	if err := c.BodyParser(&a); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateAccrualPUT(id, a)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func PatchAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateAccrual(id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func DeleteAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	err = services.DeleteAccrual(id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}