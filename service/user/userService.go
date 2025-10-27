package user

import (
	"errors"
	"log/slog"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"library/model"
	userrepo "library/repository/user"
)

type Service interface {
	Register(req model.RegisterReq) (*model.RegisterResp, error)
	Login(req model.LoginReq) (string, error)
	Me(userID uint) (*model.MeResp, error)
}

type service struct {
	repo     userrepo.Repo
	log      *slog.Logger
	secret   string
	ttlHours int
	v        *validator.Validate
}

func New(r userrepo.Repo, log *slog.Logger, secret string, ttl int, v *validator.Validate) Service {
	return &service{r, log, secret, ttl, v}
}

func (s *service) Register(req model.RegisterReq) (*model.RegisterResp, error) {
	if err := s.v.Struct(req); err != nil {
		return nil, err
	}

	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return nil, err
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	u := model.User{
		FirstName: req.FirstName, LastName: req.LastName, Address: req.Address,
		Email: req.Email, PasswordHash: string(hash), DateOfBirth: dob,
	}
	if err := s.repo.Create(&u); err != nil {
		return nil, err
	}

	s.log.Info("user registered", "user_id", u.ID, "email", u.Email)
	return &model.RegisterResp{
		ID: u.ID, FirstName: u.FirstName, LastName: u.LastName,
		Address: u.Address, Email: u.Email, DateOfBirth: dob.Format("2006-01-02"),
	}, nil
}

func (s *service) Login(req model.LoginReq) (string, error) {
	if err := s.v.Struct(req); err != nil {
		return "", err
	}
	u, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return "", errors.New("invalid credentials")
	}

	claims := jwt.MapClaims{
		"sub":   u.ID,
		"email": u.Email,
		"exp":   time.Now().Add(time.Duration(s.ttlHours) * time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}

	s.log.Info("user login", "user_id", u.ID)
	return signed, nil
}

func (s *service) Me(userID uint) (*model.MeResp, error) {
	u, err := s.repo.FindWithHistory(userID)
	if err != nil {
		return nil, err
	}

	h := make([]model.LoanHistory, 0, len(u.Loans))
	for _, l := range u.Loans {
		h = append(h, model.LoanHistory{
			BookID:     l.Book.ID,
			Title:      l.Book.Title,
			BorrowedAt: l.BorrowedAt.Format("2006-01-02"),
			DueAt:      l.DueAt.Format("2006-01-02"),
		})
	}
	return &model.MeResp{
		FullName:    u.FirstName + " " + u.LastName,
		Address:     u.Address,
		DateOfBirth: u.DateOfBirth.Format("2006-01-02"),
		History:     h,
	}, nil
}
