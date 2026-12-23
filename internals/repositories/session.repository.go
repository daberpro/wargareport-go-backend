package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository struct {
	dbconn *pgxpool.Pool
}

func NewSessionRepository(dbconn *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{dbconn: dbconn}
}

func (sr *SessionRepository) CreateSession(ctx context.Context, sessionBody dtos.SessionRequestBody) *apierrors.Error {
	const query = `
		INSERT INTO sessions (account_id, token)
		VALUES ($1, $2)
	`

	tag, err := sr.dbconn.Exec(ctx, query, sessionBody.AccountID, sessionBody.Token)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorSessionFailedToCreate
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorSessionFailedToCreate
	}

	return nil
}

func (sr *SessionRepository) GetSessionByAccountID(ctx context.Context, accountID string) (models.Session, *apierrors.Error) {
	var session models.Session

	const query = `
		SELECT 
			s.id, 
			
			a.id AS "account_id", 
			a.email AS "account_email",
			a.role AS "account_role"

			s.token, 
			s.created_at, 
			s.expired_at 
		FROM sessions s
		JOIN accounts a ON s.account_id = a.id
		WHERE account_id = $1
	`

	err := sr.dbconn.QueryRow(ctx, query, accountID).Scan(
		&session.ID,

		&session.Account.ID,
		&session.Account.Email,
		&session.Account.Role,

		&session.Token,
		&session.CreatedAt,
		&session.ExpiredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return session, apierrors.ErrorSessionNotFound
		}

		log.Println(err.Error())
		return session, apierrors.ErrorInternalServer
	}

	return session, nil
}

func (sr *SessionRepository) DeleteSessionByAccountID(ctx context.Context, accountID string) *apierrors.Error {
	const query = `
		DELETE FROM sessions
		WHERE account_id = $1
	`

	tag, err := sr.dbconn.Exec(ctx, query, accountID)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorSessionNotFound
	}

	return nil
}
