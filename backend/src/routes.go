package src

import (
	"os"
	"qr-stock-service/src/controllers"
	"qr-stock-service/src/database"
	middleware "qr-stock-service/src/middlewares"
	"qr-stock-service/src/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func RegisterRoutes(app *fiber.App) {
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"*"},
	}))
	app.Use(middleware.Timer)

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(
			&fiber.Map{
				"status":  "ok",
				"message": "QR Stock Service is running smoothly! 🚀",
				"version": os.Getenv("VERSION"),
				"uptime":  utils.GetServiceUptime(),
				"DB":      database.GetDBStatus(),
			},
		)
	})
	app.Head("/heartbeat", func(c fiber.Ctx) error { return c.Status(fiber.StatusOK).Send(nil) })

	api := app.Group("/api")
	v1 := api.Group("/v1")

	products := v1.Group("/products")
	products.Get("/", controllers.GetProducts)
	products.Get("/:id", controllers.GetProductByID)
	products.Post("/", controllers.CreateProduct)
	products.Delete("/:id", controllers.DeleteProduct)

}
