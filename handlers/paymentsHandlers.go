package handlers

import (
	"strconv"
	"time"

	"finalProject/models"
	"finalProject/responses"
	"finalProject/services"

	"github.com/gofiber/fiber/v2"
)

type PaymentRequest struct {
	EmployeeID  int     `json:"employee_id"`
	PaymentDate string  `json:"payment_date"` // yyyy-mm-dd
	Amount      float64 `json:"amount"`
	Method      string  `json:"method"`
}

func GetAllPayments(c *fiber.Ctx) error {

	method := c.Query("method") 

	list, err := services.GetAllPayments(method)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return c.JSON(list)
}

func GetPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	p, err := services.GetPayment(id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return c.JSON(p)
}

func GetEmployeePayments(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	list, err := services.GetPaymentsByEmployee(id)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return c.JSON(list)
}

func CreatePayment(c *fiber.Ctx) error {
	var req PaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	date, err := time.Parse("2006-01-02", req.PaymentDate)
	if err != nil {
		return responses.Error(c, 400, "invalid payment_date format (yyyy-mm-dd)")
	}

	p := models.Payment{
		EmployeeID:  req.EmployeeID,
		PaymentDate: date,
		Amount:      req.Amount,
		Method:      req.Method,
	}

	created, err := services.CreatePayment(p)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

func PutPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var req PaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	date, err := time.Parse("2006-01-02", req.PaymentDate)
	if err != nil {
		return responses.Error(c, 400, "invalid payment_date format (use yyyy-mm-dd)")
	}

	p := models.Payment{
		EmployeeID:  req.EmployeeID,
		PaymentDate: date,
		Amount:      req.Amount,
		Method:      req.Method,
	}

	updated, err := services.UpdatePaymentPUT(id, p)
	if err != nil {
		if err.Error() == "payment not found" {
			return responses.Error(c, 404, err.Error())
		}
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func PatchPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := services.UpdatePayment(id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.JSON(updated)
}

func DeletePayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	err = services.DeletePayment(id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return c.SendStatus(201)
}