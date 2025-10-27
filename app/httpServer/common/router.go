package common

import (
	"log/slog"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	adminctl "library/app/httpServer/controller/admin"
	bookctl "library/app/httpServer/controller/book"
	loanctl "library/app/httpServer/controller/loan"
	userctl "library/app/httpServer/controller/user"

	adminsvc "library/service/admin"
	booksvc "library/service/book"
	loansvc "library/service/loan"
	usersvc "library/service/user"

	authorrepo "library/repository/author"
	bookrepo "library/repository/book"
	genrerepo "library/repository/genre"
	loanrepo "library/repository/loan"
	userrepo "library/repository/user"

	"gorm.io/gorm"
)

type Deps struct {
	DB        *gorm.DB
	JWTSecret string
	JWTTTL    int
}

func New(d Deps) *echo.Echo {
	e := echo.New()
	e.Use(middleware.Recover(), middleware.Logger())

	logger := slog.Default()
	v := validator.New()

	// services
	us := usersvc.New(userrepo.New(d.DB), logger, d.JWTSecret, d.JWTTTL, v)
	bs := booksvc.New(bookrepo.New(d.DB))
	ls := loansvc.New(loanrepo.New(d.DB), v)
	as := adminsvc.New(authorrepo.New(d.DB), genrerepo.New(d.DB), d.DB)

	// controllers
	uc := userctl.New(us)
	bc := bookctl.New(bs)
	lc := loanctl.New(ls)
	ac := adminctl.New(as)

	// public
	e.POST("/users/register", uc.Register)
	e.POST("/users/login", uc.Login)

	// protected
	auth := e.Group("", JWTAuth(d.JWTSecret))
	auth.GET("/users/me", func(c echo.Context) error {
		uid := c.Get("user_id").(uint)
		resp, err := us.Me(uid)
		if err != nil {
			return c.JSON(500, echo.Map{"message": err.Error()})
		}
		return c.JSON(200, resp)
	})
	auth.GET("/books", bc.List)
	auth.POST("/loans", lc.Create)

	// admin (protected)
	admin := e.Group("/admin", JWTAuth(d.JWTSecret))
	admin.GET("/authors", ac.Authors)
	admin.GET("/genres", ac.Genres)
	admin.GET("/users", ac.Users)

	return e
}
