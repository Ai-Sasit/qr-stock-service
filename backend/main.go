package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"qr-stock-service/src"
	"qr-stock-service/src/database"
	"qr-stock-service/src/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

type structValidator struct {
	validate *validator.Validate
}

func (sv *structValidator) Validate(i interface{}) error {
	return sv.validate.Struct(i)
}

var logger *utils.Logger

func main() {
	logger = utils.NewLogger("")

	if err := godotenv.Load(); err != nil {
		logger.Error(fmt.Sprintf("[ERROR] cannot load .env file: %v", err), nil)
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data.db"
	}

	database.Connect(dbPath)
	database.Migrate()

	app := fiber.New(fiber.Config{
		StructValidator: &structValidator{validate: validator.New()},
		ProxyHeader:     fiber.HeaderXForwardedFor,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Proxies: []string{"127.0.0.1"},
		},
		TrustProxy: true,
	})

	src.RegisterRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Error("Error starting server: "+err.Error(), nil)
			shutdown <- syscall.SIGTERM
		}
	}()

	<-shutdown
	logger.Info("[Server] Shutting down server... 🔻", nil)

	if err := app.Shutdown(); err != nil {
		logger.Error("Error during server shutdown: "+err.Error(), nil)
		os.Exit(1)
	}
}
