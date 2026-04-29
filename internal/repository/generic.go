package repository

import (
	"turbobackend/internal/apperrors"
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Repository[T any] struct {
	Db *gorm.DB
}

func (r *Repository[T]) FindAll(c fiber.Ctx) ([]T, error) {
	results, err := gorm.G[T](r.Db).Find(c)
	if err != nil {
		return nil, apperrors.ErrServer
	}
	return results, nil
}

func (r *Repository[T]) FindOne(c fiber.Ctx, query string, args ...any) (*T, error) {
	result, err := gorm.G[T](r.Db).Where(query, args...).First(c)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, apperrors.ErrServer
	}
	return &result, nil
}

func (r *Repository[T]) Create(c fiber.Ctx, value *T) error {
	err := gorm.G[T](r.Db).Create(c, value)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return apperrors.ErrConflict
		}
		return apperrors.ErrServer
	}
	return nil
}

func (r *Repository[T]) Delete(c fiber.Ctx, query string, args ...any) error {
	_, err := gorm.G[T](r.Db).Where(query, args...).Delete(c)
	if err != nil {
		return apperrors.ErrServer
	}
	return nil
}
