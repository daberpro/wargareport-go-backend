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

type CategoryRepository struct {
	dbconn *pgxpool.Pool
}

func NewCategoryRepository(dbconn *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{
		dbconn: dbconn,
	}
}

func (cr *CategoryRepository) CreateCategory(ctx context.Context, categoryBody dtos.CategoryRequestBody) *apierrors.Error {

	const query = `
		INSERT INTO categories (
			name,
			agency_id,
			sla,
			label,
			hint
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	tag, err := cr.dbconn.Exec(
		ctx,
		query,
		categoryBody.Name,
		categoryBody.AgencyId,
		categoryBody.SLA,
		categoryBody.Label,
		categoryBody.Hint,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorCategoryFailedToCreate
	}

	return nil
}

func (cr *CategoryRepository) GetCategoryByID(ctx context.Context, id string) (models.Category, *apierrors.Error) {

	const query = `
		SELECT
			ca.id,
			ca.name,
			
			ag.id AS "agency_id",
			ag.name AS "agency_name",
			ag.jurisdiction,
			ag.hotline,
			ag.email,
			ag.address,
			ag.avg_response_time,

			ca.sla,
			ca.label,
			ca.hint,
			ca.created_at,
			ca.updated_at
		FROM categories ca
		JOIN agencies ag ON ca.agency_id = ag.id
		WHERE id = $1
	`

	var category models.Category

	err := cr.dbconn.QueryRow(ctx, query, id).Scan(
		&category.ID,
		&category.Name,

		&category.Agency.ID,
		&category.Agency.Name,
		&category.Agency.Jurisdiction,
		&category.Agency.Hotline,
		&category.Agency.Email,
		&category.Agency.Address,
		&category.Agency.AvgResponseTime,

		&category.SLA,
		&category.Label,
		&category.Hint,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		log.Println(err.Error())

		if errors.Is(err, pgx.ErrNoRows) {
			return models.Category{}, apierrors.ErrorCategoryNotFound
		}

		return models.Category{}, apierrors.ErrorInternalServer
	}

	return category, nil
}

func (cr *CategoryRepository) GetAllCategories(ctx context.Context) ([]models.Category, *apierrors.Error) {

	const query = `
		SELECT
			ca.id,
			ca.name,
			
			ag.id AS "agency_id",
			ag.name AS "agency_name",
			ag.jurisdiction,
			ag.hotline,
			ag.email,
			ag.address,
			ag.avg_response_time,

			ca.sla,
			ca.label,
			ca.hint,
			ca.created_at,
			ca.updated_at
		FROM categories ca
		JOIN agencies ag ON ca.agency_id = ag.id
		ORDER BY created_at DESC
		LIMIT 20
	`

	rows, err := cr.dbconn.Query(ctx, query)

	if err != nil {
		log.Println(err.Error())
		return []models.Category{}, apierrors.ErrorInternalServer
	}

	defer rows.Close()

	categories := make([]models.Category, 0, 20)

	for rows.Next() {
		var category models.Category

		err := rows.Scan(
			&category.ID,
			&category.Name,

			&category.Agency.ID,
			&category.Agency.Name,
			&category.Agency.Jurisdiction,
			&category.Agency.Hotline,
			&category.Agency.Email,
			&category.Agency.Address,
			&category.Agency.AvgResponseTime,

			&category.SLA,
			&category.Label,
			&category.Hint,
			&category.CreatedAt,
			&category.UpdatedAt,
		)

		if err != nil {
			log.Println(err.Error())
			return []models.Category{}, apierrors.ErrorInternalServer
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		log.Println(err.Error())
		return []models.Category{}, apierrors.ErrorInternalServer
	}

	return categories, nil
}

func (cr *CategoryRepository) UpdateCategoryByID(ctx context.Context, categoryBody dtos.CategoryRequestBody, id string) *apierrors.Error {

	const query = `
		UPDATE categories
		SET
			name = CASE
				WHEN $1 != '' THEN $1
				ELSE name
			END,
			agency_id = CASE
				WHEN $2 != '' THEN $2
				ELSE agency_id
			END,
			sla = CASE
				WHEN $3 > 0 THEN $3
				ELSE sla
			END,
			label = CASE
				WHEN $4 != '' THEN $4
				ELSE label
			END,
			hint = CASE
				WHEN $5::TEXT IS NOT NULL THEN $5
				ELSE hint
			END,
			updated_at = NOW()
		WHERE id = $6
	`

	result, err := cr.dbconn.Exec(
		ctx,
		query,
		categoryBody.Name,
		categoryBody.AgencyId,
		categoryBody.SLA,
		categoryBody.Label,
		categoryBody.Hint,
		id,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if result.RowsAffected() == 0 {
		return apierrors.ErrorCategoryNotFound
	}

	return nil
}

func (cr *CategoryRepository) DeleteCategoryByID(ctx context.Context, id string) *apierrors.Error {

	const query = `
		DELETE FROM categories
		WHERE id = $1
	`

	result, err := cr.dbconn.Exec(ctx, query, id)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if result.RowsAffected() == 0 {
		return apierrors.ErrorCategoryNotFound
	}

	return nil
}
