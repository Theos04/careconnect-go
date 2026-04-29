package main

import (
    "careconnect-go/database"   // ✅ ADD THIS
    "careconnect-go/models"     // ✅ ADD THIS
    "careconnect-go/handlers"
    "careconnect-go/middleware"

    "github.com/gofiber/fiber/v2"
)

func main() {
    app := fiber.New()

    database.Connect()
    database.DB.AutoMigrate(&models.User{})

    // Public routes
    app.Post("/register", handlers.Register)
    app.Post("/login", handlers.Login)
	

    // Protected route
    app.Get("/dashboard", middleware.Protected, func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{
            "message": "Welcome to dashboard 🚀",
        })
    })

    app.Listen(":8081")
}