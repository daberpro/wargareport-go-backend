package controllers

import (
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type UserController struct {
	us *services.UserService
	as *services.AccountService
}

func NewUserController(us *services.UserService) *UserController {
	return &UserController{
		us: us,
	}
}

func (uc *UserController) DeleteUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := uc.us.DeleteUserByID(ctx.Request.Context(), id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Success delete user",
	})
}

func (uc *UserController) GetAllUsers(ctx *gin.Context) {
	users, err := uc.us.GetAllUsers(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    users,
	})
}

func (uc *UserController) GetUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	user, err := uc.us.GetUserByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    user,
	})
}

func (uc *UserController) RegisterNewUser(ctx *gin.Context) {
	var userBody dtos.UserRequestBody
	if err := ctx.ShouldBindWith(&userBody, binding.JSON); err != nil {
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "Internal server error",
			Error:   true,
		})
		return
	}
	if err := uc.us.RegisterNewUser(ctx.Request.Context(), userBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "User created",
	})
}

func (uc *UserController) UpdateUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	var userBody dtos.UserRequestBody
	if err := ctx.ShouldBindWith(&userBody, binding.JSON); err != nil {
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "Internal server error",
			Error:   true,
		})
		return
	}
	uc.us.UpdateUserByID(ctx.Request.Context(), userBody, id)
	if err := uc.us.RegisterNewUser(ctx.Request.Context(), userBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "User updated",
	})
}
