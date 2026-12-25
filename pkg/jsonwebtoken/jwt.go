package jsonwebtoken

import (
	"errors"

	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	jwt.RegisteredClaims
	AccountInfo AccountInfo `json:"account_info"`
}

func NewJWTClaims(
	issuer string,
	issuedAt *jwt.NumericDate,
	expiredAt *jwt.NumericDate,
	accountInfo AccountInfo,
) *JWTClaims {
	return &JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			IssuedAt:  issuedAt,
			ExpiresAt: expiredAt,
		},
		AccountInfo: accountInfo,
	}
}

func GenerateToken(secret string, jc *JWTClaims) (string, error) {
	rawToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jc)
	return rawToken.SignedString([]byte(secret))
}

func VerifyToken(secret string, issuer string, tokenString string) (AccountInfo, error) {
	parsedClaims := &JWTClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		parsedClaims,
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithIssuer(issuer),
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return parsedClaims.AccountInfo, err
		}
		return AccountInfo{}, err
	}

	if !token.Valid {
		return AccountInfo{}, errors.New("invalid token")
	}

	return parsedClaims.AccountInfo, nil
}

type AccountInfo struct {
	ID    string         `json:"id"`
	Email string         `json:"email"`
	Role  enums.UserRole `json:"role"`
}
