package book

import (
	"library/model"
	bookrepo "library/repository/book"
)

type Service interface {
	List(genreID *uint) ([]model.BookResp, error)
}

type service struct{ repo bookrepo.Repo }

func New(r bookrepo.Repo) Service { return &service{r} }

func (s *service) List(genreID *uint) ([]model.BookResp, error) {
	var bs []model.Book
	var err error
	if genreID != nil {
		bs, err = s.repo.ListByGenreID(*genreID)
	} else {
		bs, err = s.repo.ListAll()
	}
	if err != nil {
		return nil, err
	}

	out := make([]model.BookResp, 0, len(bs))
	for _, b := range bs {
		gs := make([]string, 0, len(b.Genres))
		for _, g := range b.Genres {
			gs = append(gs, g.Name)
		}
		out = append(out, model.BookResp{
			ID: b.ID, Title: b.Title, Description: b.Description,
			MinAgeRestriction: b.MinAgeRestriction, CoverURL: b.CoverURL,
			AuthorName: b.Author.FirstName + " " + b.Author.LastName,
			Genres:     gs,
		})
	}
	return out, nil
}
