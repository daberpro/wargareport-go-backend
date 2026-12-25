package middlewares

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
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
		authHeader := ctx.GetHeader("Authorization")
		token, ok := strings.CutPrefix(authHeader, "Bearer ")
		token = strings.TrimSpace(token)
		if !ok || token == "" {
			abortUnauthorized(ctx, "Missing or invalid authorization token")
			return
		}

		acc, err := jsonwebtoken.VerifyToken(jwtSecret, jwtIssuer, token)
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

		if session.Token != token {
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
