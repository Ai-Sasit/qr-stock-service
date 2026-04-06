package controllers

import (
	"qr-stock-service/src/database"
	"qr-stock-service/src/interfaces"
	"qr-stock-service/src/models"
	"qr-stock-service/src/utils"
	"strings"

	"github.com/gofiber/fiber/v3"
)

var logger = utils.NewLogger("product")

func GetProducts(c fiber.Ctx) error {
	reqTag := c.Locals("X-Request-Id").(string) + "(PRC-01) "

	rows, err := database.DB.Query(`SELECT id, code FROM products ORDER BY id DESC`)
	if err != nil {
		logger.Error(reqTag+"failed to query products", utils.LogMeta{"error": err.Error()})
		return utils.ErrorResponse(c, "Failed to fetch products", fiber.StatusInternalServerError)
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Code); err != nil {
			logger.Error(reqTag+"failed to scan product row", utils.LogMeta{"error": err.Error()})
			return utils.ErrorResponse(c, "Failed to read product", fiber.StatusInternalServerError)
		}
		products = append(products, p)
	}

	logger.Info(reqTag+"fetched products", utils.LogMeta{"count": len(products)})
	return utils.SuccessResponse(c, "Products fetched", products, fiber.StatusOK)
}

func GetProductByID(c fiber.Ctx) error {
	reqTag := c.Locals("X-Request-Id").(string) + "(PRC-02) "
	id := c.Params("id")

	var p models.Product
	err := database.DB.QueryRow(`SELECT id, code FROM products WHERE id = ?`, id).Scan(&p.ID, &p.Code)
	if err != nil {
		logger.Warn(reqTag+"product not found", utils.LogMeta{"id": id})
		return utils.ErrorResponse(c, "Product not found", fiber.StatusNotFound)
	}

	logger.Info(reqTag+"fetched product", utils.LogMeta{"id": id})
	return utils.SuccessResponse(c, "Product fetched", p, fiber.StatusOK)
}

func CreateProduct(c fiber.Ctx) error {
	reqTag := c.Locals("X-Request-Id").(string) + "(PRC-03) "

	var req interfaces.CreateProductRequest
	if err := c.Bind().JSON(&req); err != nil {
		logger.Warn(reqTag+"invalid request body", utils.LogMeta{"error": err.Error()})
		return utils.ErrorResponse(c, "Invalid request body", fiber.StatusBadRequest)
	}

	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		logger.Warn(reqTag+"code is empty", nil)
		return utils.ErrorResponse(c, "Code is required", fiber.StatusBadRequest)
	}

	result, err := database.DB.Exec(`INSERT INTO products (code) VALUES (?)`, req.Code)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			logger.Warn(reqTag+"duplicate code", utils.LogMeta{"code": req.Code})
			return utils.ErrorResponse(c, "Code already exists", fiber.StatusConflict)
		}
		logger.Error(reqTag+"failed to insert product", utils.LogMeta{"error": err.Error()})
		return utils.ErrorResponse(c, "Failed to create product", fiber.StatusInternalServerError)
	}

	id, _ := result.LastInsertId()
	product := models.Product{ID: id, Code: req.Code}
	logger.Info(reqTag+"product created", utils.LogMeta{"id": id, "code": req.Code})
	return utils.SuccessResponse(c, "Product created", product, fiber.StatusCreated)
}

func DeleteProduct(c fiber.Ctx) error {
	reqTag := c.Locals("X-Request-Id").(string) + "(PRC-04) "
	id := c.Params("id")

	res, err := database.DB.Exec(`DELETE FROM products WHERE id = ?`, id)
	if err != nil {
		logger.Error(reqTag+"failed to delete product", utils.LogMeta{"id": id, "error": err.Error()})
		return utils.ErrorResponse(c, "Failed to delete product", fiber.StatusInternalServerError)
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		logger.Warn(reqTag+"product not found for delete", utils.LogMeta{"id": id})
		return utils.ErrorResponse(c, "Product not found", fiber.StatusNotFound)
	}

	logger.Info(reqTag+"product deleted", utils.LogMeta{"id": id})
	return utils.SuccessResponse(c, "Product deleted", nil, fiber.StatusOK)
}
