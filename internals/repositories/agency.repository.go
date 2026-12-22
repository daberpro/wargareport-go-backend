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

type AgencyRepository struct {
	dbconn *pgxpool.Pool
}

func NewAgencyRepository(dbconn *pgxpool.Pool) *AgencyRepository {
	return &AgencyRepository{
		dbconn: dbconn,
	}
}

func (ar *AgencyRepository) CreateAgency(ctx context.Context, agencyBody dtos.AgencyRequestBody) *apierrors.Error {

	const query = `
		INSERT INTO agencies (
			name,
			jurisdiction,
			hotline,
			email,
			address,
			avg_response_time
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	tag, err := ar.dbconn.Exec(
		ctx,
		query,
		agencyBody.Name,
		agencyBody.Jurisdiction,
		agencyBody.Hotline,
		agencyBody.Email,
		agencyBody.Address,
		agencyBody.AvgResponseTime,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorAgencyFailedToCreate
	}

	return nil
}

func (ar *AgencyRepository) GetAgencyByID(
	ctx context.Context,
	id string,
) (models.Agency, *apierrors.Error) {

	const query = `
		SELECT
			id,
			name,
			jurisdiction,
			hotline,
			email,
			address,
			avg_response_time,
			created_at,
			updated_at
		FROM agencies
		WHERE id = $1
	`

	var agency models.Agency

	err := ar.dbconn.QueryRow(ctx, query, id).Scan(
		&agency.ID,
		&agency.Name,
		&agency.Jurisdiction,
		&agency.Hotline,
		&agency.Email,
		&agency.Address,
		&agency.AvgResponseTime,
		&agency.CreatedAt,
		&agency.UpdatedAt,
	)

	if err != nil {
		log.Println(err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Agency{}, apierrors.ErrorAgencyNotFound
		}
		return models.Agency{}, apierrors.ErrorInternalServer
	}

	return agency, nil
}

func (ar *AgencyRepository) GetAllAgencies(ctx context.Context) ([]models.Agency, *apierrors.Error) {

	const query = `
		SELECT
			id,
			name,
			jurisdiction,
			hotline,
			email,
			address,
			avg_response_time,
			created_at,
			updated_at
		FROM agencies
		ORDER BY created_at DESC
		LIMIT 20
	`

	rows, err := ar.dbconn.Query(ctx, query)

	if err != nil {
		log.Println(err.Error())
		return []models.Agency{}, apierrors.ErrorInternalServer
	}

	defer rows.Close()

	agencies := make([]models.Agency, 0, 20)

	for rows.Next() {
		var agency models.Agency

		err := rows.Scan(
			&agency.ID,
			&agency.Name,
			&agency.Jurisdiction,
			&agency.Hotline,
			&agency.Email,
			&agency.Address,
			&agency.AvgResponseTime,
			&agency.CreatedAt,
			&agency.UpdatedAt,
		)

		if err != nil {
			return nil, nil
		}

		agencies = append(agencies, agency)
	}

	if err := rows.Err(); err != nil {
		return []models.Agency{}, apierrors.ErrorInternalServer
	}

	return agencies, nil
}

func (ar *AgencyRepository) UpdateAgencyByID(ctx context.Context, agencyBody dtos.AgencyRequestBody, id string) *apierrors.Error {

	const query = `
		UPDATE agencies
		SET
			name = CASE
				WHEN $1 != '' THEN $1
				ELSE name
			END,
			jurisdiction = CASE
				WHEN $2 != '' THEN $2
				ELSE jurisdiction
			END,
			hotline = CASE
				WHEN $3 != '' THEN $3
				ELSE hotline
			END,
			email = CASE
				WHEN $4 != '' THEN $4
				ELSE email
			END,
			address = CASE
				WHEN $5 != '' THEN $5
				ELSE address
			END,
			avg_response_time = CASE
				WHEN $6 > 0 THEN $6
				ELSE avg_response_time
			END,
			updated_at = NOW()
		WHERE id = $7
	`

	result, err := ar.dbconn.Exec(
		ctx,
		query,
		agencyBody.Name,
		agencyBody.Jurisdiction,
		agencyBody.Hotline,
		agencyBody.Email,
		agencyBody.Address,
		agencyBody.AvgResponseTime,
		id,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if result.RowsAffected() == 0 {
		return apierrors.ErrorAgencyNotFound
	}

	return nil
}

func (ar *AgencyRepository) DeleteAgencyByID(ctx context.Context, id string) *apierrors.Error {

	const query = `
		DELETE FROM agencies
		WHERE id = $1
	`

	result, err := ar.dbconn.Exec(ctx, query, id)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if result.RowsAffected() == 0 {
		return apierrors.ErrorAccountNotFound
	}

	return nil
}

// type AgencyRepository struct {
// 	dbconn *pgxpool.Pool
// }

// func NewAgencyRepository(dbconn *pgxpool.Pool) *AgencyRepository {
// 	return &AgencyRepository{
// 		dbconn: dbconn,
// 	}
// }

// func (ar *AgencyRepository) Create(ctx context.Context, accountBody dtos.AgencyRequestBody) *apierrors.Error {

// 	return nil

// }

// func (ar *AgencyRepository) GetAccountById(ctx context.Context, id string) (models.Agency, *apierrors.Error) {
// 	return models.Agency{}, nil
// }

// func (ar *AgencyRepository) GetAllAccounts(ctx context.Context, id string) ([]models.Agency, *apierrors.Error) {
// 	return []models.Agency{}, nil
// }

// func (ar *AgencyRepository) UpdateAccountById(ctx context.Context, accountBody dtos.AgencyRequestBody, id string) *apierrors.Error {

// 	return nil
// }

// func (ar *AgencyRepository) DeleteAccountById(ctx context.Context, id string) *apierrors.Error {
// 	return nil
// }
