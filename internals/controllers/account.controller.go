package controllers

import (
	"log"
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type AccountController struct {
	as *services.AccountService
}

func NewAccountController(as *services.AccountService) *AccountController {
	return &AccountController{
		as: as,
	}
}

func (ac *AccountController) GetAllAccounts(ctx *gin.Context) {
	accounts, err := ac.as.GetAllAccounts(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    accounts,
	})
}

func (ac *AccountController) GetAccountById(ctx *gin.Context) {
	id := ctx.Param("id")
	account, err := ac.as.GetAccountById(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    account,
	})
}

func (ac *AccountController) F(ctx *gin.Context) {

	var accountBody dtos.AccountRequestBody
	if err := ctx.ShouldBindWith(&accountBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := ac.as.RegisterNewAccount(ctx.Request.Context(), accountBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Account created",
	})

}
