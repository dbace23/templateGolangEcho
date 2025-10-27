package model

type RegisterReq struct {
	FirstName   string `json:"first_name" validate:"required"`
	LastName    string `json:"last_name" validate:"required"`
	Address     string `json:"address" validate:"required"`
	Email       string `json:"email" validate:"required,email"`
	Password    string `json:"password" validate:"required,min=6"`
	DateOfBirth string `json:"date_of_birth" validate:"required"` // "YYYY-MM-DD"
}
type RegisterResp struct {
	ID          uint   `json:"id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Address     string `json:"address"`
	Email       string `json:"email"`
	DateOfBirth string `json:"date_of_birth"`
}

type LoginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
type TokenResp struct {
	AccessToken string `json:"access_token"`
}

type BookResp struct {
	ID                uint     `json:"id"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	MinAgeRestriction int      `json:"min_age_restriction"`
	CoverURL          string   `json:"cover_url"`
	AuthorName        string   `json:"author"`
	Genres            []string `json:"genres"`
}

type LoanCreateReq struct {
	BookID   uint `json:"book_id" validate:"required"`
	Duration int  `json:"duration" validate:"required,min=1,max=60"`
}

type MeResp struct {
	FullName    string        `json:"full_name"`
	Address     string        `json:"address"`
	DateOfBirth string        `json:"date_of_birth"`
	History     []LoanHistory `json:"history"`
}
type LoanHistory struct {
	BookID     uint   `json:"book_id"`
	Title      string `json:"title"`
	BorrowedAt string `json:"borrowed_at"`
	DueAt      string `json:"due_at"`
}
