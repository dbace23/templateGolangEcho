package loan

import (
	"time"

	"library/model"
	loanrepo "library/repository/loan"

	"github.com/go-playground/validator/v10"
)

type Service interface {
	Create(userID uint, req model.LoanCreateReq) (*model.Loan, error)
}

type service struct {
	repo loanrepo.Repo
	v    *validator.Validate
}

func New(r loanrepo.Repo, v *validator.Validate) Service { return &service{r, v} }

func (s *service) Create(userID uint, req model.LoanCreateReq) (*model.Loan, error) {
	if err := s.v.Struct(req); err != nil {
		return nil, err
	}
	now := time.Now()
	l := &model.Loan{UserID: userID, BookID: req.BookID, BorrowedAt: now, DueAt: now.AddDate(0, 0, req.Duration)}
	if err := s.repo.Create(l); err != nil {
		return nil, err
	}
	return l, nil
}
