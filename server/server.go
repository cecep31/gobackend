package server

import (
	"os"
	"strconv"
	"strings"

	"gobackend/pkg"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/etag"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func setupMiddlewares(app *fiber.App) {
	app.Use(helmet.New())
	app.Use(recover.New())
	if os.Getenv("ALLOW_ORIGIN") != "" {
		app.Use(cors.New(cors.Config{
			AllowOrigins: []string{"https://pilput.dev", "http://pilput.me", "https://dash.pilput.dev", "http://pilput.test", "http://localhost:3000", "http://localhost:5432"},
		}))
	} else {
		app.Use(cors.New(cors.Config{}))
	}
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed, // 1
	}))

	app.Use(etag.New())
	if os.Getenv("LIMITER") != "" {
		max, _ := strconv.Atoi(os.Getenv("LIMITER"))
		app.Use(limiter.New(limiter.Config{
			Max: max,
		}))
	}
}

func Create() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			if e, ok := err.(*pkg.Error); ok {
				return ctx.Status(e.Status).JSON(e)
			} else if e, ok := err.(*fiber.Error); ok {
				return ctx.Status(e.Code).JSON(pkg.Error{Success: false, Message: e.Message})
			} else {
				return ctx.Status(500).JSON(pkg.Error{Success: false, Message: err.Error()})
			}
		},
		AppName:   "pilput-turbo",
		BodyLimit: 100 * 1024 * 1024,
	})

	setupMiddlewares(app)

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello, World!",
		})
	})

	return app
}

func Listen(app *fiber.App) error {
	app.Use(handleNotFound)
	return app.Listen(getPort())
}

func handleNotFound(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNotFound)
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + strings.TrimPrefix(port, ":")
}
