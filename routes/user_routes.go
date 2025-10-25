package routes

import (
	handler "github.com/EzraFathurrahman/go-mongo.git/handlers"
	"github.com/gofiber/fiber/v2"
)

func SetupUserRoutes(app *fiber.App) {
	user := app.Group("/users")
	user.Post("/", handler.CreateUsers)
	user.Put("/:id", handler.UpdateUser)
	user.Get("/", handler.GetUsers)
	user.Get("/:id", handler.GetUsersByID)
	user.Delete("/:id", handler.DeleteUser)
}
