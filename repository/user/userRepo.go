package user

import (
	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	Create(*model.User) error
	FindByEmail(email string) (*model.User, error)
	FindWithHistory(userID uint) (*model.User, error)
}

type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) Create(u *model.User) error { return r.db.Create(u).Error }

func (r *repo) FindByEmail(email string) (*model.User, error) {
	var u model.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repo) FindWithHistory(userID uint) (*model.User, error) {
	var u model.User
	err := r.db.Preload("Loans.Book").First(&u, userID).Error
	return &u, err
}
