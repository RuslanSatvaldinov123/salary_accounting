package handlers

import (
	"strconv"

	"finalProject/models"
	"finalProject/responses"
	"finalProject/services"

	"github.com/gofiber/fiber/v2"
)

type UpdateRoleRequest struct {
	Role string `json:"role"`
}

// POST /employee-projects
func AddEmployeeToProject(c *fiber.Ctx) error {
	var ep models.EmployeeProject
	if err := c.BodyParser(&ep); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := services.AddEmployeeToProject(ep)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// GET /employees/:id/projects
func GetEmployeeProjects(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	list, err := services.GetProjectsByEmployee(id)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return c.JSON(list)
}

// GET /projects/:id/employees
func GetProjectEmployees(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	list, err := services.GetEmployeesByProject(id)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return c.JSON(list)
}




// DELETE /employee-projects/:employee_id/:project_id
func DeleteEmployeeProject(c *fiber.Ctx) error {
	employeeID, err := strconv.Atoi(c.Params("employee_id"))
	if err != nil {
		return responses.Error(c, 400, "invalid employee_id")
	}
	projectID, err := strconv.Atoi(c.Params("project_id"))
	if err != nil {
		return responses.Error(c, 400, "invalid project_id")
	}

	err = services.RemoveEmployeeFromProject(employeeID, projectID)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

