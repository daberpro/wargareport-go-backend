package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/lib/globalinterface"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/jackc/pgx/v5"
)

type CitizenRepository struct{}

func NewCitizenRepository() *CitizenRepository {
	return &CitizenRepository{}
}

func (cr *CitizenRepository) CreateCitizen(ctx context.Context, dbconn globalinterface.DBInterface, user models.Citizen) *apierrors.Error {
	const query = `
		INSERT INTO users (
			account_id,
			fullname,
			phone,
			nik,
			email_dispatch,
			sms_dispatch,
			weekly_subscription
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	tag, err := dbconn.Exec(ctx, query,
		user.Account.ID,
		user.Fullname,
		user.Phone,
		user.NIK,
		user.EmailDispatch,
		user.SMSDispatch,
		user.WeeklySubscription,
	)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorCitizenFailedToCreate
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorCitizenFailedToCreate
	}

	return nil
}

func (cr *CitizenRepository) GetCitizenByAccountID(ctx context.Context, dbconn globalinterface.DBInterface, id string) (models.Citizen, *apierrors.Error) {
	var user models.Citizen

	const query = `
		SELECT
			u.id,
			
			a.id AS "account_id",
			a.email,
			a.password,
			a.role,
			a.created_at,
			a.updated_at AS "account_updated_at",
			a.avatar,

			u.fullname,
			u.phone,
			u.nik,
			u.email_dispatch,
			u.sms_dispatch,
			u.weekly_subscription,
			u.updated_at
		FROM users u
		JOIN accounts a ON u.account_id = a.id
		WHERE a.id = $1
	`

	err := dbconn.QueryRow(ctx, query, id).Scan(
		&user.ID,

		&user.Account.ID,
		&user.Account.Email,
		&user.Account.Password,
		&user.Account.Role,
		&user.Account.CreatedAt,
		&user.Account.UpdatedAt,
		&user.Account.Avatar,

		&user.Fullname,
		&user.Phone,
		&user.NIK,
		&user.EmailDispatch,
		&user.SMSDispatch,
		&user.WeeklySubscription,
		&user.UpdatedAt,
	)
	if err != nil {
		log.Println(err.Error())

		if errors.Is(err, pgx.ErrNoRows) {
			return user, apierrors.ErrorCitizenNotFound
		}

		return user, apierrors.ErrorInternalServer
	}

	return user, nil
}

func (cr *CitizenRepository) GetAllCitizens(ctx context.Context, dbconn globalinterface.DBInterface) ([]models.Citizen, *apierrors.Error) {
	users := make([]models.Citizen, 0, 20)

	const query = `
		SELECT
			u.id,
			
			a.id AS "account_id",
			a.email,
			a.role,
			a.avatar,
			a.created_at,

			u.fullname,
			u.phone,
			u.nik,
			u.email_dispatch,
			u.sms_dispatch,
			u.weekly_subscription,
			u.updated_at
		FROM users u
		JOIN accounts a ON a.id = u.account_id
		LIMIT 20
	`

	rows, err := dbconn.Query(ctx, query)
	if err != nil {
		log.Println(err.Error())
		return users, apierrors.ErrorInternalServer
	}
	defer rows.Close()

	for rows.Next() {
		var user models.Citizen

		err := rows.Scan(
			&user.ID,

			&user.Account.ID,
			&user.Account.Email,
			&user.Account.Role,
			&user.Account.Avatar,
			&user.Account.CreatedAt,

			&user.Fullname,
			&user.Phone,
			&user.NIK,
			&user.EmailDispatch,
			&user.SMSDispatch,
			&user.WeeklySubscription,
			&user.UpdatedAt,
		)
		if err != nil {
			log.Println(err.Error())
			return users, apierrors.ErrorInternalServer
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		log.Println(err.Error())
		return users, apierrors.ErrorInternalServer
	}

	return users, nil
}

func (cr *CitizenRepository) GetCitizenByNIK(ctx context.Context, dbconn globalinterface.DBInterface, nik string) (models.Citizen, *apierrors.Error) {
	query := `
		SELECT 
			id,
			account_id,
			fullname,
			phone,
			nik,
			email_dispatch,
			sms_dispatch,
			weekly_subscription,
			updated_at
		FROM users
		WHERE nik=$1
	`
	var user models.Citizen
	if err := dbconn.QueryRow(ctx, query, nik).Scan(
		&user.ID,
		&user.Account.ID,
		&user.Fullname,
		&user.Phone,
		&user.NIK,
		&user.EmailDispatch,
		&user.SMSDispatch,
		&user.WeeklySubscription,
		&user.UpdatedAt,
	); err != nil {
		log.Println(err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Citizen{}, apierrors.ErrorCitizenNotFound
		}
		return models.Citizen{}, apierrors.ErrorInternalServer

	}
	return user, nil
}

func (cr *CitizenRepository) UpdateCitizenByAccountID(ctx context.Context, dbconn globalinterface.DBInterface, user models.Citizen, id string) *apierrors.Error {
	const query = `
		UPDATE users
		SET
			fullname = CASE WHEN $1 != '' THEN $1 ELSE fullname END,
			phone = CASE WHEN $2 != '' THEN $2 ELSE phone END,
			email_dispatch = CASE WHEN $3 != email_dispatch THEN $3 ELSE email_dispatch END,
			sms_dispatch = CASE WHEN $4 != sms_dispatch THEN $4 ELSE sms_dispatch END,
			weekly_subscription = CASE WHEN $5 != weekly_subscription THEN $5 ELSE weekly_subscription END,
			updated_at = NOW()
		WHERE account_id = $6
	`

	tag, err := dbconn.Exec(ctx, query,
		user.Fullname,
		user.Phone,
		user.EmailDispatch,
		user.SMSDispatch,
		user.WeeklySubscription,
		id,
	)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorCitizenNotFound
	}

	return nil
}
