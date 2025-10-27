package loan

import (
	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	Create(*model.Loan) error
}

type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) Create(l *model.Loan) error { return r.db.Create(l).Error }
