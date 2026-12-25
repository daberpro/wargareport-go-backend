package middlewares

import (
	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/pkg/jsonwebtoken"
	"github.com/gin-gonic/gin"
)

const AccountContextKey = "account"

func GetContextAccount(ctx *gin.Context) (jsonwebtoken.AccountInfo, *apierrors.Error) {
	rawAccount, ok := ctx.Get(AccountContextKey)
	if !ok {
		return jsonwebtoken.AccountInfo{}, apierrors.ErrorMiddlewareFailedGetAccount
	}

	account, ok := rawAccount.(jsonwebtoken.AccountInfo)
	if !ok {
		return jsonwebtoken.AccountInfo{}, apierrors.ErrorInternalServer
	}

	return account, nil
}
