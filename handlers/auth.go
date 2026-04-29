package handlers

import (
	"careconnect-go/database"
	"careconnect-go/models"
	"careconnect-go/utils"

	"github.com/gofiber/fiber/v2"
)

// Register
func Register(c *fiber.Ctx) error {
	var user models.User

	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	// Save to DB
	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "User creation failed"})
	}

	return c.JSON(user)
}

// Login
func Login(c *fiber.Ctx) error {
	var input models.User
	var user models.User

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	// Find user
	if err := database.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "User not found"})
	}

	if user.Password != input.Password {
		return c.Status(401).JSON(fiber.Map{"error": "Wrong password"})
	}

	token, _ := utils.GenerateToken(user.ID, user.Role)

	return c.JSON(fiber.Map{
		"token": token,
	})
}