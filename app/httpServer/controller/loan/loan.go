package loan

import (
	"net/http"

	"library/model"
	loansvc "library/service/loan"

	"github.com/labstack/echo/v4"
)

type Controller struct{ s loansvc.Service }

func New(s loansvc.Service) *Controller { return &Controller{s} }

func (c *Controller) Create(ctx echo.Context) error {
	uid := ctx.Get("user_id").(uint)
	var req model.LoanCreateReq
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": "invalid body"})
	}
	l, err := c.s.Create(uid, req)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusCreated, l)
}
