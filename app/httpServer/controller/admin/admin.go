package admin

import (
	"net/http"

	adminsvc "library/service/admin"

	"github.com/labstack/echo/v4"
)

type Controller struct{ s adminsvc.Service }

func New(s adminsvc.Service) *Controller { return &Controller{s} }

func (c *Controller) Authors(ctx echo.Context) error {
	rows, err := c.s.Authors()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusOK, rows)
}
func (c *Controller) Genres(ctx echo.Context) error {
	rows, err := c.s.Genres()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusOK, rows)
}
func (c *Controller) Users(ctx echo.Context) error {
	rows, err := c.s.TopUsers()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusOK, rows)
}
