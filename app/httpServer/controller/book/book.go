package book

import (
	"net/http"
	"strconv"

	booksvc "library/service/book"

	"github.com/labstack/echo/v4"
)

type Controller struct{ s booksvc.Service }

func New(s booksvc.Service) *Controller { return &Controller{s} }

func (c *Controller) List(ctx echo.Context) error {
	var gid *uint
	if v := ctx.QueryParam("genre"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			u := uint(n)
			gid = &u
		}
	}
	out, err := c.s.List(gid)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusOK, out)
}
