package genre

import "gorm.io/gorm"

type GenreAgg struct {
	GenreID   uint   `json:"genre_id"`
	GenreName string `json:"genre_name"`
	LoanCount int64  `json:"loan_count"`
}

type Repo interface {
	AggGenres() ([]GenreAgg, error)
}

type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) AggGenres() ([]GenreAgg, error) {
	var rows []GenreAgg
	err := r.db.Raw(`
		SELECT g.id AS genre_id, g.name AS genre_name, COUNT(l.id) AS loan_count
		FROM genres g
		LEFT JOIN book_genres bg ON bg.genre_id = g.id
		LEFT JOIN loans l ON l.book_id = bg.book_id
		GROUP BY g.id, g.name
		ORDER BY loan_count DESC
	`).Scan(&rows).Error
	return rows, err
}
