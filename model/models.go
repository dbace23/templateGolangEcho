package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint      `gorm:"primaryKey"`
	FirstName    string    `gorm:"not null"`
	LastName     string    `gorm:"not null"`
	Address      string    `gorm:"not null"`
	Email        string    `gorm:"uniqueIndex;not null"`
	PasswordHash string    `gorm:"not null"`
	DateOfBirth  time.Time `gorm:"not null"`
	Loans        []Loan    `gorm:"foreignKey:UserID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

type Author struct {
	ID        uint   `gorm:"primaryKey"`
	FirstName string `gorm:"not null"`
	LastName  string `gorm:"not null"`
	Books     []Book
}

type Genre struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"uniqueIndex;not null"`
	Books []Book `gorm:"many2many:book_genres;"`
}

type Book struct {
	ID                uint   `gorm:"primaryKey"`
	Title             string `gorm:"not null"`
	Description       string `gorm:"not null"`
	MinAgeRestriction int    `gorm:"not null"`
	CoverURL          string `gorm:"not null"`
	AuthorID          uint   `gorm:"not null"`
	Author            Author
	Genres            []Genre `gorm:"many2many:book_genres;"`
	Loans             []Loan
}

type Loan struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null"`
	BookID     uint      `gorm:"not null"`
	BorrowedAt time.Time `gorm:"not null"`
	DueAt      time.Time `gorm:"not null"`
	User       User
	Book       Book
}
