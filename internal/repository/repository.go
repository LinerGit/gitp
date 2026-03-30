package repository

import (
	"context"
	"errors"
	"fmt"

	"parser/internal/model"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type Repository struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewRepository(db *gorm.DB, logger *zerolog.Logger) *Repository {
	return &Repository{
		db:     db,
		logger: logger,
	}
}

func (r *Repository) GetBookById(ctx context.Context, bookID uint64) (model.Book, error) {
	var book model.Book
	res := r.db.WithContext(ctx).First(&book, bookID)
	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return model.Book{}, fmt.Errorf("book not found")
	} else if res.Error != nil {
		r.logger.Err(res.Error).Msg("failed to get book id")
	} else {
		r.logger.Info().Msg("GET request succeded")
	}
	return book, nil
}
