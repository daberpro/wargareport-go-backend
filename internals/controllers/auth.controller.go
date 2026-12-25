package controllers

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/lib"
	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/daberpro/wargareport-go-backend/pkg/argon2hash"
	"github.com/daberpro/wargareport-go-backend/pkg/jsonwebtoken"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/golang-jwt/jwt/v5"
)

type AuthController struct {
	aus       *services.AuthService
	acs       *services.AccountService
	jwtSecret string
	jwtIssuer string
}

func NewAuthController(aus *services.AuthService, acs *services.AccountService, jwtSecret, jwtIssuer string) *AuthController {
	return &AuthController{
		aus:       aus,
		acs:       acs,
		jwtSecret: jwtSecret,
		jwtIssuer: jwtIssuer,
	}
}

func (ar *AuthController) Login(ctx *gin.Context) {

	cookieDomain := os.Getenv("COOKIE_DOMAIN")
	cookieSecure := os.Getenv("COOKIE_SECURE")

	cookieToken, cookieErr := ctx.Cookie(string(enums.DefaultConfigCookieName))
	if cookieErr != nil && !errors.Is(cookieErr, http.ErrNoCookie) {
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "Internal server error",
			Error:   true,
		})
		return
	}

	if cookieErr == nil && cookieToken != "" {
		ctx.JSON(http.StatusConflict, dtos.Response{
			Message: "Already logged in, please logout first",
			Error:   true,
		})
		return
	}

	validatorDefinition := lib.ValidatorDefinition{
		"Email": {
			"alias":    "email",
			"required": "email is required",
			"email":    "please use valid email format",
		},
		"Password": {
			"alias":    "password",
			"required": "password is required",
		},
	}

	var loginBody dtos.AuthRequestBody
	if err := ctx.ShouldBindWith(&loginBody, binding.JSON); err != nil {
		log.Println(err.Error())
		wrongInputs := lib.GetValidatorError(err, validatorDefinition)
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message:          "Bad request",
			Error:            true,
			ValidationErrors: wrongInputs,
		})
		return
	}

	account, err := ar.acs.GetAccountWithPasswordByEmail(ctx.Request.Context(), loginBody.Email)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	session, err := ar.aus.GetSessionByAccountID(ctx.Request.Context(), account.ID)
	if err != nil && !errors.Is(err.Error, apierrors.ErrorSessionNotFound.Error) {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	if session.ID != "" {
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "please logout first",
			Error:   true,
		})
		return
	}

	a2hc := argon2hash.NewDefaultArgon2HashConfig()
	if err := a2hc.Compare(account.Password, loginBody.Password); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusUnauthorized, dtos.Response{
			Message: "Email or password wrong",
			Error:   true,
		})
		return
	}

	timeCreated := time.Now()
	jwtClaims := jsonwebtoken.NewJWTClaims(
		ar.jwtIssuer,
		jwt.NewNumericDate(timeCreated),
		jwt.NewNumericDate(timeCreated.Add(time.Hour*24)),
		jsonwebtoken.AccountInfo{
			ID:    account.ID,
			Email: account.Email,
			Role:  account.Role,
		},
	)
	token, jwtErr := jsonwebtoken.GenerateToken(ar.jwtSecret, jwtClaims)
	if jwtErr != nil {
		log.Print(jwtErr.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "Internal server error",
			Error:   true,
		})
		return
	}

	sessionBody := dtos.SessionRequestBody{
		AccountID: account.ID,
		Token:     token,
		CreatedAt: timeCreated,
		ExpiredAt: jwtClaims.ExpiresAt.Time,
	}
	if err := ar.aus.CreateSession(ctx.Request.Context(), sessionBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	maxAge := int(time.Until(jwtClaims.ExpiresAt.Time).Seconds())
	isCookieNeedSecure, _ := strconv.ParseBool(cookieSecure)
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		string(enums.DefaultConfigCookieName),
		token,
		maxAge,
		"/",
		cookieDomain,
		isCookieNeedSecure,
		true,
	)

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Login success",
		Data: dtos.AuthResponseBody{
			Token: token,
		},
	})
}
