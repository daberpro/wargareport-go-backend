package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/daberpro/warga-report-go-backend/internals/apierrors"
	"github.com/daberpro/warga-report-go-backend/internals/dtos"
	"github.com/daberpro/warga-report-go-backend/internals/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	dbconn *pgxpool.Pool
}

func NewUserRepository(dbconn *pgxpool.Pool) *UserRepository {
	return &UserRepository{dbconn: dbconn}
}

func (ur *UserRepository) CreateUser(ctx context.Context, userBody dtos.UserRequestBody) *apierrors.Error {
	const query = `
		INSERT INTO users (
			account_id,
			fullname,
			phone,
			nik,
			avatar,
			email_dispatch,
			sms_dispatch,
			weekly_subscription
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	tag, err := ur.dbconn.Exec(ctx, query,
		userBody.AccountId,
		userBody.Fullname,
		userBody.Phone,
		userBody.NIK,
		userBody.Avatar,
		userBody.EmailDispatch,
		userBody.SMSDispatch,
		userBody.WeeklySubscription,
	)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorUserFailedToCreate
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorUserFailedToCreate
	}

	return nil
}

func (ur *UserRepository) GetUserByID(ctx context.Context, id string) (models.User, *apierrors.Error) {
	var user models.User

	const query = `
		SELECT
			id,
			account_id,
			fullname,
			phone,
			nik,
			avatar,
			email_dispatch,
			sms_dispatch,
			weekly_subscription,
			updated_at
		FROM users
		WHERE id = $1
	`

	err := ur.dbconn.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Account.ID,
		&user.Fullname,
		&user.Phone,
		&user.NIK,
		&user.Avatar,
		&user.EmailDispatch,
		&user.SMSDispatch,
		&user.WeeklySubscription,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, apierrors.ErrorUserNotFound
		}

		log.Println(err.Error())
		return user, apierrors.ErrorInternalServer
	}

	return user, nil
}

func (ur *UserRepository) GetAllUsers(ctx context.Context) ([]models.User, *apierrors.Error) {
	users := make([]models.User, 0, 20)

	const query = `
		SELECT
			id,
			account_id,
			fullname,
			phone,
			nik,
			avatar,
			email_dispatch,
			sms_dispatch,
			weekly_subscription,
			updated_at
		FROM users
	`

	rows, err := ur.dbconn.Query(ctx, query)
	if err != nil {
		log.Println(err.Error())
		return users, apierrors.ErrorInternalServer
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.Account.ID,
			&user.Fullname,
			&user.Phone,
			&user.NIK,
			&user.Avatar,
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

func (ur *UserRepository) UpdateUserByID(ctx context.Context, userBody dtos.UserRequestBody, id string) *apierrors.Error {
	const query = `
		UPDATE users
		SET
			account_id = CASE WHEN $1 != '' THEN $1 ELSE account_id END,
			fullname = CASE WHEN $2::TEXT IS NOT NULL THEN $2 ELSE fullname END,
			phone = CASE WHEN $3 != '' THEN $3 ELSE phone END,
			nik = CASE WHEN $4 != '' THEN $4 ELSE nik END,
			avatar = CASE WHEN $5::TEXT IS NOT NULL THEN $5 ELSE avatar END,
			email_dispatch = $6,
			sms_dispatch = $7,
			weekly_subscription = $8,
			updated_at = NOW()
		WHERE id = $9
	`

	tag, err := ur.dbconn.Exec(ctx, query,
		userBody.AccountId,
		userBody.Fullname,
		userBody.Phone,
		userBody.NIK,
		userBody.Avatar,
		userBody.EmailDispatch,
		userBody.SMSDispatch,
		userBody.WeeklySubscription,
		id,
	)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorUserNotFound
	}

	return nil
}

func (ur *UserRepository) DeleteUserByID(ctx context.Context, id string) *apierrors.Error {
	const query = `
		DELETE FROM users
		WHERE id = $1
	`

	tag, err := ur.dbconn.Exec(ctx, query, id)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorUserNotFound
	}

	return nil
}

func (ur *UserRepository) GetUserWithAccountByAccountID(ctx context.Context, accountID string) (models.User, *apierrors.Error) {
	var user models.User

	const query = `
		SELECT
			u.id,
			u.account_id,
			a.email,
			a.password,
			a.role,
			u.fullname,
			u.phone,
			u.nik,
			u.avatar,
			u.email_dispatch,
			u.sms_dispatch,
			u.weekly_subscription,
			u.updated_at
		FROM users u
		INNER JOIN accounts a ON a.id = u.account_id
		WHERE u.account_id = $1
	`

	err := ur.dbconn.QueryRow(ctx, query, accountID).Scan(
		&user.ID,
		&user.Account.ID,
		&user.Account.Email,
		&user.Account.Password,
		&user.Account.Role,
		&user.Fullname,
		&user.Phone,
		&user.NIK,
		&user.Avatar,
		&user.EmailDispatch,
		&user.SMSDispatch,
		&user.WeeklySubscription,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, apierrors.ErrorUserNotFound
		}

		log.Println(err.Error())
		return user, apierrors.ErrorInternalServer
	}

	return user, nil
}
