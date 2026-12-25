package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type SessionService struct {
	sr *repositories.SessionRepository
}

func NewSessionService(sr *repositories.SessionRepository) *SessionService {
	return &SessionService{
		sr: sr,
	}
}

func (ss *SessionService) CreateNewSession(ctx context.Context, sessionBody dtos.SessionRequestBody) *apierrors.Error {
	return ss.sr.CreateSession(ctx, models.Session{
		Account: models.Account{
			ID: sessionBody.AccountID,
		},
		Token:     sessionBody.Token,
		CreatedAt: sessionBody.CreatedAt,
		ExpiredAt: sessionBody.ExpiredAt,
	})
}

func (ss *SessionService) DeleteSessionByAccountID(ctx context.Context, accountID string) *apierrors.Error {
	return ss.sr.DeleteSessionByAccountID(ctx, accountID)
}

func (ss *SessionService) GetSessionByAccountID(ctx context.Context, accountID string) (srb dtos.SessionResponseBody, er *apierrors.Error) {
	sm, er := ss.sr.GetSessionByAccountID(ctx, accountID)
	if er != nil {
		return dtos.SessionResponseBody{}, er
	}

	srb = dtos.SessionResponseBody{
		ID: sm.ID,
		Account: dtos.AccountResponseBody{
			ID:        sm.Account.ID,
			Email:     sm.Account.Email,
			Role:      sm.Account.Role,
			CreatedAt: sm.Account.CreatedAt,
			UpdatedAt: sm.Account.UpdatedAt,
		},
		Token:     sm.Token,
		CreatedAt: sm.CreatedAt,
		ExpiredAt: sm.ExpiredAt,
	}
	return
}
