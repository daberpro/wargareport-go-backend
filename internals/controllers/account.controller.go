package controllers

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/daberpro/wargareport-go-backend/pkg/jsonwebtoken"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type AccountController struct {
	as *services.AccountService
	ss *services.SessionService
}

func NewAccountController(as *services.AccountService, ss *services.SessionService) *AccountController {
	return &AccountController{
		as: as,
		ss: ss,
	}
}

func (ac *AccountController) LogoutAccount(ctx *gin.Context) {

	cookieDomain := os.Getenv("COOKIE_DOMAIN")
	cookieSecure := os.Getenv("COOKIE_SECURE")

	rawAccount, ok := ctx.Get("account")
	if !ok {
		ctx.JSON(http.StatusUnauthorized, dtos.Response{
			Message: "Please re-login",
			Error:   true,
		})
		return
	}

	account := rawAccount.(jsonwebtoken.AccountInfo)
	err := ac.ss.DeleteSessionByAccountID(ctx.Request.Context(), account.ID)
	if err != nil {
		if errors.Is(err.Error, apierrors.ErrorSessionNotFound.Error) {
			ctx.JSON(http.StatusForbidden, dtos.Response{
				Message: "Invalid session, please login!",
				Error:   true,
			})
			return
		}
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	isCookieNeedSecure, _ := strconv.ParseBool(cookieSecure)
	ctx.SetCookie(
		string(enums.DefaultConfigCookieName),
		"",
		-1,
		"/",
		cookieDomain,
		isCookieNeedSecure,
		true,
	)
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Session deleted",
	})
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

func (ac *AccountController) RegisterNewAccount(ctx *gin.Context) {

	var accountBody dtos.AccountRequestBody
	if err := ctx.ShouldBindWith(&accountBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	_, err := ac.as.RegisterNewAccount(ctx.Request.Context(), accountBody)
	if err != nil {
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
