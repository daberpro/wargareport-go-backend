package middlewares

import (
	"errors"
	"log"
	"net/http"
	"slices"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/daberpro/wargareport-go-backend/pkg/jsonwebtoken"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func abortUnauthorized(ctx *gin.Context, msg string) {
	ctx.AbortWithStatusJSON(http.StatusUnauthorized, dtos.Response{
		Message: msg,
		Error:   true,
	})
}

func AuthAccount(aus *services.AuthService, jwtSecret, jwtIssuer string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		cookieToken, err := ctx.Cookie(string(enums.DefaultConfigCookieName))
		if err != nil && errors.Is(err, http.ErrNoCookie) {
			abortUnauthorized(ctx, "Missing or invalid cookie")
			return
		}

		if cookieToken == "" {
			abortUnauthorized(ctx, "Missing or invalid authorization token")
			return
		}

		acc, err := jsonwebtoken.VerifyToken(jwtSecret, jwtIssuer, cookieToken)
		isExpired := errors.Is(err, jwt.ErrTokenExpired)
		if err != nil && !isExpired {
			log.Println(err.Error())
			abortUnauthorized(ctx, "Missing or invalid authorization token")
			return
		}

		session, apiErr := aus.GetSessionByAccountID(ctx.Request.Context(), acc.ID)
		if apiErr != nil {
			if errors.Is(apiErr.Error, apierrors.ErrorSessionNotFound.Error) {
				abortUnauthorized(ctx, "Please login!")
				return
			}
			ctx.AbortWithStatusJSON(apiErr.Code, dtos.Response{
				Message: apiErr.Error.Error(),
				Error:   true,
			})
			return
		}

		if session.Token != cookieToken {
			abortUnauthorized(ctx, "Please login!")
			return
		}

		if isExpired {
			if delErr := aus.DeleteSessionByAccountID(ctx.Request.Context(), acc.ID); delErr != nil {
				log.Println(delErr.Error.Error())
				ctx.AbortWithStatusJSON(delErr.Code, dtos.Response{
					Message: delErr.Error.Error(),
					Error:   true,
				})
				return
			}
			abortUnauthorized(ctx, "Session expired, please login!")
			return
		}

		ctx.Set("account", acc)
		ctx.Next()
	}
}

func AuthRole(acceptedRoles ...enums.UserRole) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		rawAccount, ok := ctx.Get("account")
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, dtos.Response{
				Message: "Please re-login",
				Error:   true,
			})
			return
		}

		account, ok := rawAccount.(jsonwebtoken.AccountInfo)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, dtos.Response{
				Message: "Internal server error",
				Error:   true,
			})
			return
		}

		if !slices.Contains(acceptedRoles, account.Role) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, dtos.Response{
				Message: "Forbidden access",
				Error:   true,
			})
			return
		}

		ctx.Next()
	}
}
