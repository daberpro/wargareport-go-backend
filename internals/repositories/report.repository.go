package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/daberpro/warga-report-go-backend/internals/apierrors"
	"github.com/daberpro/warga-report-go-backend/internals/dtos"
	"github.com/daberpro/warga-report-go-backend/internals/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportRepository struct {
	dbconn *pgxpool.Pool
}

func NewReportRepository(dbconn *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{dbconn: dbconn}
}

func (rr *ReportRepository) CreateReport(ctx context.Context, reportBody dtos.ReportRequestBody) *apierrors.Error {
	coordinate := pgtype.Point{
		P: pgtype.Vec2{
			X: reportBody.Coordinate.Long,
			Y: reportBody.Coordinate.Lat,
		},
		Valid: true,
	}

	const query = `
		INSERT INTO reports (
			title,
			details,
			is_anon,
			district,
			street,
			coordinate,
			email_alert,
			sms_alert,
			report_status,
			category_id,
			user_id,
			priority
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12
		)
	`

	tag, err := rr.dbconn.Exec(ctx, query,
		reportBody.Title,
		reportBody.Details,
		reportBody.IsAnon,
		reportBody.District,
		reportBody.Street,
		coordinate,
		reportBody.EmailAlert,
		reportBody.SMSAlert,
		reportBody.ReportStatus,
		reportBody.Category,
		reportBody.UserId,
		reportBody.Priority,
	)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorReportFailedToCreate
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorReportFailedToCreate
	}

	return nil
}

func (rr *ReportRepository) GetReportByID(ctx context.Context, id string) (models.Report, *apierrors.Error) {
	var report models.Report

	const query = `
		SELECT
			id,
			title,
			details,
			is_anon,
			district,
			street,
			coordinate,
			email_alert,
			sms_alert,
			report_status,
			created_at,
			updated_at,
			category_id,
			user_id,
			officer_id,
			priority
		FROM reports
		WHERE id = $1
	`

	err := rr.dbconn.QueryRow(ctx, query, id).Scan(
		&report.ID,
		&report.Title,
		&report.Details,
		&report.IsAnon,
		&report.District,
		&report.Street,
		&report.Coordinate,
		&report.EmailAlert,
		&report.SMSAlert,
		&report.ReportStatus,
		&report.CreatedAt,
		&report.UpdatedAt,
		&report.CategoryID,
		&report.UserID,
		&report.OfficerID,
		&report.Priority,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return report, apierrors.ErrorReportNotFound
		}

		log.Println(err.Error())
		return report, apierrors.ErrorInternalServer
	}

	return report, nil
}

func (rr *ReportRepository) UpdateReportByID(ctx context.Context, id string, officerID *string, reportStatus string) *apierrors.Error {
	const query = `
		UPDATE reports
		SET
			officer_id = CASE WHEN $1::UUID IS NOT NULL THEN $1 ELSE officer_id END,
			report_status = CASE WHEN $2 != '' THEN $2 ELSE report_status END,
			updated_at = NOW()
		WHERE id = $3
	`

	tag, err := rr.dbconn.Exec(ctx, query, officerID, reportStatus, id)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorReportNotFound
	}

	return nil
}
