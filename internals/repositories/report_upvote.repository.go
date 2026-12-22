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

type ReportUpvoteRepository struct {
	dbconn *pgxpool.Pool
}

func NewReportUpvoteRepository(dbconn *pgxpool.Pool) *ReportUpvoteRepository {
	return &ReportUpvoteRepository{dbconn: dbconn}
}

func (rur *ReportUpvoteRepository) CreateReportUpvote(ctx context.Context, upvoteBody dtos.ReportUpvoteRequestBody) *apierrors.Error {
	const query = `
		INSERT INTO report_upvotes (report_id, user_id)
		VALUES ($1, $2)
	`

	tag, err := rur.dbconn.Exec(ctx, query, upvoteBody.ReportID, upvoteBody.UserID)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorReportUpvoteFailedToCreate
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorReportUpvoteFailedToCreate
	}

	return nil
}

func (rur *ReportUpvoteRepository) GetTotalUpvoteByReportID(ctx context.Context, reportID string) (models.ReportUpvoteCounts, *apierrors.Error) {
	var upvote models.ReportUpvoteCounts

	const query = `
		SELECT COUNT(*) AS "total_upvote"
		FROM report_upvotes
		WHERE report_id = $1
		GROUP BY report_id
	`

	err := rur.dbconn.QueryRow(ctx, query, reportID).Scan(&upvote.TotalUpvote)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return upvote, apierrors.ErrorReportUpvoteNotFound
		}

		log.Println(err.Error())
		return upvote, apierrors.ErrorInternalServer
	}

	return upvote, nil
}

func (rur *ReportUpvoteRepository) DeleteReportUpvote(ctx context.Context, reportID string, userID string) *apierrors.Error {
	const query = `
		DELETE FROM report_upvotes
		WHERE report_id = $1 AND user_id = $2
	`

	tag, err := rur.dbconn.Exec(ctx, query, reportID, userID)
	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorReportUpvoteNotFound
	}

	return nil
}
