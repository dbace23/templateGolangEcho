package user

import (
	"net/http"

	"library/model"
	usersvc "library/service/user"

	"github.com/labstack/echo/v4"
)

type Controller struct{ s usersvc.Service }

func New(s usersvc.Service) *Controller { return &Controller{s} }

func (c *Controller) Register(ctx echo.Context) error {
	var req model.RegisterReq
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": "invalid body"})
	}
	resp, err := c.s.Register(req)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusCreated, echo.Map{"message": "success", "data": resp})
}

func (c *Controller) Login(ctx echo.Context) error {
	var req model.LoginReq
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": "invalid body"})
	}
	token, err := c.s.Login(req)
	if err != nil {
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusOK, model.TokenResp{AccessToken: token})
}
