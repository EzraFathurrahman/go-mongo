package main

import (
	"log"

	"github.com/EzraFathurrahman/go-mongo.git/config"
	"github.com/EzraFathurrahman/go-mongo.git/routes"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	config.ConnectMongo()

	routes.SetupUserRoutes(app)
	log.Fatal(app.Listen(":3000"))
}
