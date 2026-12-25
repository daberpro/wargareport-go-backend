package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/pkg/argon2hash"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	dbconn *pgxpool.Pool
}

func NewAccountRepository(dbconn *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{
		dbconn: dbconn,
	}
}

func (ar *AccountRepository) Create(ctx context.Context, account models.Account) (string, *apierrors.Error) {

	query := `
		INSERT INTO accounts (
			email,
			password,
			role
		)
		VALUES ($1, $2, $3)
		RETURNING id;
	`

	a2hc := argon2hash.NewDefaultArgon2HashConfig()
	row := ar.dbconn.QueryRow(
		ctx,
		query,
		account.Email,
		a2hc.Hash(account.Password),
		account.Role,
	)

	var id string
	if err := row.Scan(&id); err != nil {
		log.Println(err.Error(), account.Role)
		return "", apierrors.ErrorInternalServer
	}

	return id, nil
}

func (ar *AccountRepository) GetAccountByID(ctx context.Context, id string) (models.Account, *apierrors.Error) {

	query := `
		SELECT
			id,
			email,
			password,
			role,
			created_at,
			updated_at
		FROM accounts
		WHERE id = $1
	`

	var am models.Account

	err := ar.dbconn.QueryRow(ctx, query, id).Scan(
		&am.ID,
		&am.Email,
		&am.Password,
		&am.Role,
		&am.CreatedAt,
		&am.UpdatedAt,
	)

	if err != nil {
		log.Println(err.Error())

		if errors.Is(err, pgx.ErrNoRows) {
			return models.Account{}, apierrors.ErrorAccountNotFound
		}

		return models.Account{}, apierrors.ErrorInternalServer
	}

	return am, nil
}

func (ar *AccountRepository) GetAllAccounts(ctx context.Context) ([]models.Account, *apierrors.Error) {

	query := `
		SELECT
			id,
			email,
			password,
			role,
			created_at,
			updated_at
		FROM accounts
		LIMIT 20
	`

	ams := make([]models.Account, 0, 20)

	rows, err := ar.dbconn.Query(ctx, query)

	if err != nil {
		log.Println(err.Error())
		return []models.Account{}, apierrors.ErrorInternalServer
	}

	defer rows.Close()

	for rows.Next() {
		var am models.Account

		if err := rows.Scan(
			&am.ID,
			&am.Email,
			&am.Password,
			&am.Role,
			&am.CreatedAt,
			&am.UpdatedAt,
		); err != nil {
			log.Println(err.Error())
			return []models.Account{}, apierrors.ErrorInternalServer
		}

		ams = append(ams, am)
	}

	if err := rows.Err(); err != nil {
		log.Println(err.Error())
		return []models.Account{}, apierrors.ErrorInternalServer
	}

	return ams, nil
}

func (ar *AccountRepository) UpdateAccountByID(ctx context.Context, accountBody dtos.AccountRequestBody, id string) *apierrors.Error {

	query := `
		UPDATE accounts
		SET
			role = CASE
				WHEN $1 != '' THEN $1
				ELSE role
			END,
			password = CASE
				WHEN $2 != '' THEN $2
				ELSE password
			END
		WHERE id = $3
	`

	tag, err := ar.dbconn.Exec(
		ctx,
		query,
		accountBody.Role,
		accountBody.Password,
		id,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorAccountNotFound
	}

	return nil
}

func (ar *AccountRepository) GetAccountByEmail(ctx context.Context, email string) (models.Account, *apierrors.Error) {
	query := `
		SELECT 
			id,
			email,
			password,
			role,
			created_at,
			updated_at
		FROM 
			accounts
		WHERE 
			email=$1
	`

	var account models.Account
	row := ar.dbconn.QueryRow(ctx, query, email)
	if err := row.Scan(
		&account.ID,
		&account.Email,
		&account.Password,
		&account.Role,
		&account.CreatedAt,
		&account.UpdatedAt,
	); err != nil {
		log.Println(err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Account{}, apierrors.ErrorAccountNotFound
		}
		return models.Account{}, apierrors.ErrorInternalServer
	}

	return account, nil

}

func (ar *AccountRepository) DeleteAccountByID(ctx context.Context, id string) *apierrors.Error {

	query := `
		DELETE FROM accounts
		WHERE id = $1
	`

	tag, err := ar.dbconn.Exec(ctx, query, id)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorAccountNotFound
	}

	return nil
}
