package main

import (
	"turbobackend/internal/models"
	"turbobackend/internal/repository"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"turbobackend/internal/apperrors"
)

func main() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&models.Product{})

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			message := err.Error()

			switch err {
			case apperrors.ErrNotFound:
				code = fiber.StatusNotFound
			case apperrors.ErrConflict:
				code = fiber.StatusConflict
			case apperrors.ErrBadRequest:
				code = fiber.StatusBadRequest
			}

			return c.Status(code).JSON(fiber.Map{
				"error": message,
			})
		},
	})

	productRepo := repository.Repository[models.Product]{Db: db}
	app.Get("/api", func(c fiber.Ctx) error {
		product, err := productRepo.FindOne(c, "code = ?", "D42a")
		if err != nil {
			return err
		}
		return c.JSON(product)
	})
	fmt.Println("Hello")
	app.Listen(":3000")
}
