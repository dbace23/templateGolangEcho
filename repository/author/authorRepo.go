package author

import "gorm.io/gorm"

type AuthorAgg struct {
	AuthorID   uint   `json:"author_id"`
	AuthorName string `json:"author_name"`
	BookCount  int64  `json:"book_count"`
}

type Repo interface {
	AggAuthors() ([]AuthorAgg, error)
}

type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) AggAuthors() ([]AuthorAgg, error) {
	var rows []AuthorAgg
	err := r.db.Raw(`
		SELECT a.id AS author_id, a.first_name || ' ' || a.last_name AS author_name,
		       COUNT(b.id) AS book_count
		FROM authors a
		LEFT JOIN books b ON b.author_id = a.id
		GROUP BY a.id, author_name
		ORDER BY book_count DESC
	`).Scan(&rows).Error
	return rows, err
}
