package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type AuthService struct {
	sr *repositories.SessionRepository
}

func NewAuthService(sr *repositories.SessionRepository) *AuthService {
	return &AuthService{
		sr: sr,
	}
}

func (as *AuthService) CreateSession(ctx context.Context, sessionBody dtos.SessionRequestBody) *apierrors.Error {
	return as.sr.CreateSession(ctx, models.Session{
		Account: models.Account{
			ID: sessionBody.AccountID,
		},
		Token:     sessionBody.Token,
		CreatedAt: sessionBody.CreatedAt,
		ExpiredAt: sessionBody.ExpiredAt,
	})
}

func (as *AuthService) DeleteSessionByAccountID(ctx context.Context, accountId string) *apierrors.Error {
	return as.sr.DeleteSessionByAccountID(ctx, accountId)
}

func (as *AuthService) GetSessionByAccountID(ctx context.Context, accountId string) (srb dtos.SessionResponseBody, err *apierrors.Error) {
	sm, err := as.sr.GetSessionByAccountID(ctx, accountId)
	if err != nil {
		return dtos.SessionResponseBody{}, err
	}

	srb = dtos.SessionResponseBody{
		ID: sm.ID,
		Account: dtos.AccountResponseBody{
			ID:    sm.Account.ID,
			Email: sm.Account.Email,
			Role:  sm.Account.Role,
		},
		Token:     sm.Token,
		CreatedAt: sm.CreatedAt,
		ExpiredAt: sm.ExpiredAt,
	}

	return
}
