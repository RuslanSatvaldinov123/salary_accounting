package handlers

import (
	"strconv"

	"finalProject/models"

	"github.com/gofiber/fiber/v2"

	"finalProject/responses"
	"finalProject/services"
)

func GetAllDepartments(c *fiber.Ctx) error {
	departments, err := services.GetAllDepartments()
	if err != nil {
		responses.Error(c , 400 , "error")
	}
	return c.JSON(departments)
}    

func GetDepartment(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id , err := strconv.Atoi(idStr)
	if err != nil {
		responses.Error(c , 404 , "id not found ")
	}
	dep , err := services.GetDepartment(id)
	if err != nil {
		return responses.Error(c , 400 , "invalid id or data ")
	}
	return c.JSON(dep)
}

func DeleteDepartment(c *fiber.Ctx) error {
	id , err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c , 400 , "id not found ")
	}
	if err := services.DeleteDepartment(id); err != nil {
		return responses.Error(c , 400 , "id not found ")
	}
	return responses.Error(c , 400 , "invalid id or data ")
}

func PutDepartment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var dep models.Department
	if err := c.BodyParser(&dep); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdateDepartmentPUT(id, dep)
	if err != nil {
		return responses.Error(c , 404 , "invalid data ")
	}

	return c.JSON(updated)
}

func UpdateDep(c *fiber.Ctx) error {
	id , err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c , 400 , "invalid id")
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c , 500 , "invalid json")
	}
	dep , err := services.UpdateDepartment(id , data)
	if err != nil {
		return responses.Error(c , 404 , "invalid id or data ")
	}
	return c.JSON(dep)
}

func CreateDep(c *fiber.Ctx) error {
	var dep models.Department
	if err := c.BodyParser(&dep); err != nil {
		return responses.Error(c , 404 , "invalid json ")
	}
	createdDep , err := services.CreateDepartment(dep)
	if err != nil {
		return responses.Error(c , 404 , "error")
	}
	return c.Status(201).JSON(createdDep)
}