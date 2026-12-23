package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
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

func (rr *ReportRepository) GetAllReports(ctx context.Context) ([]models.Report, *apierrors.Error) {

	const query = `
		SELECT
			r.id,
			r.title,
			r.details,
			r.is_anon,
			r.district,
			r.street,
			r.coordinate,
			r.email_alert,
			r.sms_alert,
			r.report_status,
			r.created_at,
			r.updated_at,
			
			c.category_id,
			c.name,
			c.sla,
			c.label,

			ag.id AS "agency_id",
			ag.name AS "agency_name",
			ag.jurisdiction,
			ag.hotline,
			ag.email,
			ag.address,
			ag.avg_response_time,

			u.fullname,
			u.phone,
			u.nik,
			u.avatar,
			
			r.officer_id,
			r.priority

		FROM reports r
		JOIN categories ca
		JOIN users u
		JOIN agencies ag
		LIMIT 20
	`

	rows, err := rr.dbconn.Query(ctx, query)
	if err != nil {
		log.Println(err.Error())
		return []models.Report{}, apierrors.ErrorInternalServer
	}
	defer rows.Close()

	reports := make([]models.Report, 0, 20)
	for rows.Next() {

		var report models.Report
		if err := rows.Scan(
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

			&report.Category.ID,
			&report.Category.Name,
			&report.Category.SLA,
			&report.Category.Label,

			&report.Category.Agency.ID,
			&report.Category.Agency.Name,
			&report.Category.Agency.Jurisdiction,
			&report.Category.Agency.Hotline,
			&report.Category.Agency.Email,
			&report.Category.Agency.Address,
			&report.Category.Agency.AvgResponseTime,

			&report.User.Fullname,
			&report.User.Phone,
			&report.User.NIK,
			&report.User.Avatar,

			&report.Officer,
			&report.Priority,
		); err != nil {
			log.Println(err.Error())
			return []models.Report{}, apierrors.ErrorInternalServer
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func (rr *ReportRepository) GetReportByID(ctx context.Context, id string) (models.Report, *apierrors.Error) {
	var report models.Report

	const query = `
		SELECT
			r.id,
			r.title,
			r.details,
			r.is_anon,
			r.district,
			r.street,
			r.coordinate,
			r.email_alert,
			r.sms_alert,
			r.report_status,
			r.created_at,
			r.updated_at,
			
			c.category_id,
			c.name,
			c.sla,
			c.label,

			ag.id AS "agency_id",
			ag.name AS "agency_name",
			ag.jurisdiction,
			ag.hotline,
			ag.email,
			ag.address,
			ag.avg_response_time,

			u.fullname,
			u.phone,
			u.nik,
			u.avatar,
			
			r.officer_id,
			r.priority

		FROM reports r
		JOIN categories ca
		JOIN users u
		JOIN agencies ag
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

		&report.Category.ID,
		&report.Category.Name,
		&report.Category.SLA,
		&report.Category.Label,

		&report.Category.Agency.ID,
		&report.Category.Agency.Name,
		&report.Category.Agency.Jurisdiction,
		&report.Category.Agency.Hotline,
		&report.Category.Agency.Email,
		&report.Category.Agency.Address,
		&report.Category.Agency.AvgResponseTime,

		&report.User.Fullname,
		&report.User.Phone,
		&report.User.NIK,
		&report.User.Avatar,

		&report.Officer,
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

func (rr *ReportRepository) UpdateReportByID(ctx context.Context, id string, statusBody dtos.ReportStatusRequestBody) *apierrors.Error {
	const query = `
		UPDATE reports
		SET
			officer_id = CASE WHEN $1 != '' IS NOT NULL THEN $1 ELSE officer_id END,
			report_status = CASE WHEN $2 != '' THEN $2 ELSE report_status END,
			updated_at = NOW()
		WHERE id = $3
	`

	tag, err := rr.dbconn.Exec(ctx, query, statusBody.OfficerId, statusBody.ReportStatus, id)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorReportNotFound
	}

	return nil
}
