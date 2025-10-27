package admin

import (
	authorrepo "library/repository/author"
	genrerepo "library/repository/genre"

	"gorm.io/gorm"
)

type Service interface {
	Authors() ([]authorrepo.AuthorAgg, error)
	Genres() ([]genrerepo.GenreAgg, error)
	TopUsers() ([]map[string]any, error)
}

type service struct {
	a  authorrepo.Repo
	g  genrerepo.Repo
	db *gorm.DB
}

func New(a authorrepo.Repo, g genrerepo.Repo, db *gorm.DB) Service { return &service{a, g, db} }

func (s *service) Authors() ([]authorrepo.AuthorAgg, error) { return s.a.AggAuthors() }
func (s *service) Genres() ([]genrerepo.GenreAgg, error)    { return s.g.AggGenres() }

func (s *service) TopUsers() ([]map[string]any, error) {
	var rows []map[string]any
	err := s.db.Raw(`
		SELECT u.id, u.first_name || ' ' || u.last_name AS full_name, COUNT(l.id) AS total_loans
		FROM users u
		LEFT JOIN loans l ON l.user_id = u.id
		GROUP BY u.id, full_name
		ORDER BY total_loans DESC
		LIMIT 5
	`).Scan(&rows).Error
	return rows, err
}
