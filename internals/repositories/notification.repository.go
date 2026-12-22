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

type NotificationRepository struct {
	dbconn *pgxpool.Pool
}

func NewNotificationRepository(dbconn *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{
		dbconn: dbconn,
	}
}

func (nr *NotificationRepository) CreateNotification(ctx context.Context, notificationBody dtos.NotificationRequestBody, reportID string, userID string) *apierrors.Error {

	const query = `
		INSERT INTO notifications (
			report_id,
			user_id,
			title,
			category,
			content
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	tag, err := nr.dbconn.Exec(
		ctx,
		query,
		reportID,
		userID,
		notificationBody.Title,
		notificationBody.Category,
		notificationBody.Content,
	)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorNotificationFailedToCreate
	}

	return nil
}

func (nr *NotificationRepository) GetNotificationByID(ctx context.Context, id string) (models.Notification, *apierrors.Error) {

	const query = `
		SELECT
			id,
			report_id,
			user_id,
			title,
			category,
			created_at,
			read_at,
			content
		FROM notifications
		WHERE id = $1
	`

	var notification models.Notification

	err := nr.dbconn.QueryRow(ctx, query, id).Scan(
		&notification.ID,
		&notification.ReportID,
		&notification.UserID,
		&notification.Title,
		&notification.Category,
		&notification.CreatedAt,
		&notification.ReadAt,
		&notification.Content,
	)

	if err != nil {
		log.Println(err.Error())

		if errors.Is(err, pgx.ErrNoRows) {
			return models.Notification{}, apierrors.ErrorNotificationNotFound
		}

		return models.Notification{}, apierrors.ErrorInternalServer
	}

	return notification, nil
}

func (nr *NotificationRepository) MarkNotificationAsRead(ctx context.Context, id string) *apierrors.Error {

	const query = `
		UPDATE notifications
		SET read_at = NOW()
		WHERE id = $1
		AND read_at IS NULL
	`

	tag, err := nr.dbconn.Exec(ctx, query, id)

	if err != nil {
		log.Println(err.Error())
		return apierrors.ErrorInternalServer
	}

	if tag.RowsAffected() == 0 {
		return apierrors.ErrorNotificationNotFound
	}

	return nil
}
