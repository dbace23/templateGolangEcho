package book

import (
	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	ListAll() ([]model.Book, error)
	ListByGenreID(genreID uint) ([]model.Book, error)
}

type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) ListAll() ([]model.Book, error) {
	var bs []model.Book
	err := r.db.Preload("Author").Preload("Genres").Find(&bs).Error
	return bs, err
}

func (r *repo) ListByGenreID(genreID uint) ([]model.Book, error) {
	var bs []model.Book
	err := r.db.Joins(`JOIN book_genres bg ON bg.book_id = books.id AND bg.genre_id = ?`, genreID).
		Preload("Author").Preload("Genres").Find(&bs).Error
	return bs, err
}
