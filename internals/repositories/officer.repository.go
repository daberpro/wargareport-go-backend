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

type OfficerRepository struct {
	dbconn *pgxpool.Pool
}

func NewOfficerRepository(dbconn *pgxpool.Pool) *OfficerRepository {
	return &OfficerRepository{
		dbconn: dbconn,
	}
}

func (or *OfficerRepository) CreateOfficer(ctx context.Context, officerBody dtos.OfficerRequestBody) *apierrors.Error {

	const query = `
		INSERT INTO officers (
			account_id,
			fullname,
			agency_id,
			badge_number,
			division
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	tag, err := or.dbconn.Exec(
		ctx,
		query,
		officerBody.AccountId,
		officerBody.Fullname,
		officerBody.AgencyId,
		officerBody.BadgeNumber,
		officerBody.Division,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorOfficerFailedToCreate
	}

	return nil
}

func (or *OfficerRepository) GetOfficerByID(ctx context.Context, id string) (models.Officer, *apierrors.Error) {

	const query = `
		SELECT
			o.id,
			
			ac.id AS "account_id",
			ac.email AS "account_email",
			ac.password,
			ac.role,
			ac.created_at AS "account_created_at",
			ac.updated_at AS "account_updated_at",
			
			o.fullname,
			
			ag.id AS "agency_id",
			ag.name,
			ag.jurisdiction,
			ag.hotline,
			ag.email AS "agency_email",
			ag.address,
			ag.avg_response_time

			o.badge_number,
			o.division
		FROM officers o
		JOIN accounts ac ON o.account_id = ac.id 
		JOIN agencies ag ON o.agency_id = ag.id
		WHERE id = $1
	`

	var officer models.Officer

	err := or.dbconn.QueryRow(ctx, query, id).Scan(
		&officer.ID,

		&officer.Account.ID,
		&officer.Account.Email,
		&officer.Account.Password,
		&officer.Account.Role,
		&officer.Account.CreatedAt,
		&officer.Account.UpdatedAt,

		&officer.Fullname,

		&officer.Agency.ID,
		&officer.Agency.Name,
		&officer.Agency.Jurisdiction,
		&officer.Agency.Hotline,
		&officer.Agency.Email,
		&officer.Agency.Address,
		&officer.Agency.AvgResponseTime,

		&officer.BadgeNumber,
		&officer.Division,
	)

	if err != nil {
		log.Println(err.Error())

		if errors.Is(err, pgx.ErrNoRows) {
			return models.Officer{}, apierrors.ErrorOfficerNotFound
		}

		return models.Officer{}, apierrors.ErrorInternalServer
	}

	return officer, nil
}

func (or *OfficerRepository) GetAllOfficers(ctx context.Context) ([]models.Officer, *apierrors.Error) {

	const query = `
		SELECT
			o.id,
			
			ac.id AS "account_id",
			ac.email AS "account_email",
			ac.password,
			ac.role,
			ac.created_at AS "account_created_at",
			ac.updated_at AS "account_updated_at",
			
			o.fullname,
			
			ag.id AS "agency_id",
			ag.name,
			ag.jurisdiction,
			ag.hotline,
			ag.email AS "agency_email",
			ag.address,
			ag.avg_response_time

			o.badge_number,
			o.division
		FROM officers o
		JOIN accounts ac ON o.account_id = ac.id 
		JOIN agencies ag ON o.agency_id = ag.id
		LIMIT 20
	`

	officers := make([]models.Officer, 0, 20)

	rows, err := or.dbconn.Query(ctx, query)

	if err != nil {
		log.Println(err.Error())
		return []models.Officer{}, apierrors.ErrorInternalServer
	}

	defer rows.Close()

	for rows.Next() {
		var officer models.Officer

		if err := rows.Scan(
			&officer.ID,

			&officer.Account.ID,
			&officer.Account.Email,
			&officer.Account.Password,
			&officer.Account.Role,
			&officer.Account.CreatedAt,
			&officer.Account.UpdatedAt,

			&officer.Fullname,

			&officer.Agency.ID,
			&officer.Agency.Name,
			&officer.Agency.Jurisdiction,
			&officer.Agency.Hotline,
			&officer.Agency.Email,
			&officer.Agency.Address,
			&officer.Agency.AvgResponseTime,

			&officer.BadgeNumber,
			&officer.Division,
		); err != nil {
			log.Println(err.Error())
			return []models.Officer{}, apierrors.ErrorInternalServer
		}

		officers = append(officers, officer)
	}

	if err := rows.Err(); err != nil {
		log.Println(err.Error())
		return []models.Officer{}, apierrors.ErrorInternalServer
	}

	return officers, nil
}

func (or *OfficerRepository) UpdateOfficerByID(ctx context.Context, officerBody dtos.OfficerRequestBody, id string) *apierrors.Error {

	const query = `
		UPDATE officers
		SET
			account_id = CASE
				WHEN $1 != '' THEN $1
				ELSE account_id
			END,
			fullname = CASE
				WHEN $2 != '' THEN $2
				ELSE fullname
			END,
			agency_id = CASE
				WHEN $3 != '' THEN $3
				ELSE agency_id
			END,
			badge_number = CASE
				WHEN $4 != '' THEN $4
				ELSE badge_number
			END,
			division = CASE
				WHEN $5 != '' THEN $5
				ELSE division
			END
		WHERE id = $6
	`

	tag, err := or.dbconn.Exec(
		ctx,
		query,
		officerBody.AccountId,
		officerBody.Fullname,
		officerBody.AgencyId,
		officerBody.BadgeNumber,
		officerBody.Division,
		id,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorOfficerNotFound
	}

	return nil
}

func (or *OfficerRepository) DeleteOfficerByID(ctx context.Context, id string) *apierrors.Error {

	const query = `
		DELETE FROM officers
		WHERE id = $1
	`

	tag, err := or.dbconn.Exec(ctx, query, id)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorOfficerNotFound
	}

	return nil
}
