package repositories

import (
	"context"
	"log"

	"github.com/daberpro/warga-report-go-backend/internals/apierrors"
	"github.com/daberpro/warga-report-go-backend/internals/dtos"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EvidenceRepository struct {
	dbconn *pgxpool.Pool
}

func NewEvidenceRepository(dbconn *pgxpool.Pool) *EvidenceRepository {
	return &EvidenceRepository{
		dbconn: dbconn,
	}
}

func (er *EvidenceRepository) CreateEvidence(ctx context.Context, evidenceBody dtos.EvidenceRequestBody, reportID string) *apierrors.Error {

	const query = `
		INSERT INTO evidences (
			filename,
			file_type,
			size,
			report_id
		)
		VALUES ($1, $2, $3, $4)
	`

	tag, err := er.dbconn.Exec(
		ctx,
		query,
		evidenceBody.Filename,
		evidenceBody.FileType,
		evidenceBody.Size,
		reportID,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorEvidenceFailedToCreate
	}

	return nil
}

func (er *EvidenceRepository) DeleteEvidenceByID(ctx context.Context, id string) *apierrors.Error {

	const query = `
		DELETE FROM evidences
		WHERE id = $1
	`

	tag, err := er.dbconn.Exec(ctx, query, id)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorEvidenceNotFound
	}

	return nil
}
