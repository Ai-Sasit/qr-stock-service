package middleware

import (
	"fmt"
	"math"
	"math/rand"
	"qr-stock-service/src/utils"
	"time"

	"github.com/gofiber/fiber/v3"
)

var logger = utils.NewLogger("")

func Timer(c fiber.Ctx) error {
	start := time.Now()
	requestId := "[" + rendomHex(start.Nanosecond()+rand.Intn(1000)) + "] "
	c.Locals("X-Request-Id", requestId)

	logger.Info(requestId+"[\x1b[95mSTART\x1b[0m] "+c.Method()+" "+c.OriginalURL(), nil)

	err := c.Next()

	duration := float64(time.Since(start).Microseconds()) / 1000.0
	roundedDuration := math.Round(duration*100) / 100

	if roundedDuration > 1000 {
		logger.Warn(requestId+"[\x1b[95mEND\x1b[0m] Time used: "+fmt.Sprintf("%.2f", roundedDuration/1000)+" s", nil)
	} else {
		logger.Info(requestId+"[\x1b[95mEND\x1b[0m] Time used: "+fmt.Sprintf("%.2f", roundedDuration)+" ms", nil)
	}

	return err
}

func rendomHex(number int) string {
	return fmt.Sprintf("%x", number)
}
