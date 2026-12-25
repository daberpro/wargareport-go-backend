package services

import (
	"context"
	"log"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CitizenService struct {
	ur     *repositories.CitizenRepository
	ar     *repositories.AccountRepository
	dbconn *pgxpool.Pool
}

func NewCitizenService(ur *repositories.CitizenRepository, dbconn *pgxpool.Pool) *CitizenService {
	return &CitizenService{
		ur:     ur,
		dbconn: dbconn,
	}
}

func (cs *CitizenService) GetAllCitizens(ctx context.Context) (crbs []dtos.CitizenResponseBody, er *apierrors.Error) {

	cms, er := cs.ur.GetAllCitizens(ctx, cs.dbconn)
	if er != nil {
		return []dtos.CitizenResponseBody{}, er
	}

	crbs = make([]dtos.CitizenResponseBody, 0, 20)
	for _, cm := range cms {
		crbs = append(crbs, dtos.CitizenResponseBody{
			ID: cm.ID,
			Account: dtos.AccountResponseBody{
				ID:        cm.Account.ID,
				Email:     cm.Account.Email,
				Role:      cm.Account.Role,
				Avatar:    cm.Account.Avatar,
				CreatedAt: cm.Account.CreatedAt,
				UpdatedAt: cm.Account.UpdatedAt,
			},
			Fullname:           cm.Fullname,
			Phone:              cm.Phone,
			NIK:                cm.NIK,
			EmailDispatch:      cm.EmailDispatch,
			SMSDispatch:        cm.SMSDispatch,
			WeeklySubscription: cm.WeeklySubscription,
			UpdatedAt:          cm.UpdatedAt,
		})
	}
	return
}

func (cs *CitizenService) GetCitizenByAccountId(ctx context.Context, id string) (urb dtos.CitizenResponseBody, er *apierrors.Error) {

	cm, er := cs.ur.GetCitizenByAccountID(ctx, cs.dbconn, id)
	if er != nil {
		return dtos.CitizenResponseBody{}, er
	}

	urb = dtos.CitizenResponseBody{
		ID: cm.ID,
		Account: dtos.AccountResponseBody{
			ID:        cm.Account.ID,
			Email:     cm.Account.Email,
			Role:      cm.Account.Role,
			Avatar:    cm.Account.Avatar,
			CreatedAt: cm.Account.CreatedAt,
			UpdatedAt: cm.Account.UpdatedAt,
		},
		Fullname:           cm.Fullname,
		Phone:              cm.Phone,
		NIK:                cm.NIK,
		EmailDispatch:      cm.EmailDispatch,
		SMSDispatch:        cm.SMSDispatch,
		WeeklySubscription: cm.WeeklySubscription,
		UpdatedAt:          cm.UpdatedAt,
	}

	return
}

func (cs *CitizenService) GetCitizenByAccountID(ctx context.Context, accountId string) (urb dtos.CitizenResponseBody, er *apierrors.Error) {

	cm, er := cs.ur.GetCitizenByAccountID(ctx, cs.dbconn, accountId)
	if er != nil {
		return dtos.CitizenResponseBody{}, er
	}

	urb = dtos.CitizenResponseBody{
		ID: cm.ID,
		Account: dtos.AccountResponseBody{
			ID:        cm.Account.ID,
			Email:     cm.Account.Email,
			Role:      cm.Account.Role,
			Avatar:    cm.Account.Avatar,
			CreatedAt: cm.Account.CreatedAt,
			UpdatedAt: cm.Account.UpdatedAt,
		},
		Fullname:           cm.Fullname,
		Phone:              cm.Phone,
		NIK:                cm.NIK,
		EmailDispatch:      cm.EmailDispatch,
		SMSDispatch:        cm.SMSDispatch,
		WeeklySubscription: cm.WeeklySubscription,
		UpdatedAt:          cm.UpdatedAt,
	}

	return
}

func (cs *CitizenService) RegisterNewCitizen(ctx context.Context, userBody dtos.CitizenRequestBody) (err *apierrors.Error) {

	trx, trxErr := cs.dbconn.Begin(ctx)
	if trxErr != nil {
		log.Println(trxErr.Error())
		err = apierrors.ErrorInternalServer
		return
	}

	defer trx.Rollback(ctx)

	id, err := cs.ar.Create(ctx, trx, models.Account{
		Email:    userBody.Account.Email,
		Role:     userBody.Account.Role,
		Password: userBody.Account.Password,
	})

	if err != nil {
		return
	}

	err = cs.ur.CreateCitizen(ctx, trx, models.Citizen{
		Account: models.Account{
			ID: id,
		},
		Fullname: userBody.Fullname,
		Phone:    userBody.Phone,
		NIK:      userBody.NIK,
	})

	if err != nil {
		return
	}

	if trxErr := trx.Commit(ctx); trxErr != nil {
		log.Println(trxErr.Error())
		return apierrors.ErrorInternalServer
	}

	return nil
}

func (cs *CitizenService) UpdateCitizenByAccountID(ctx context.Context, userBody dtos.CitizenUpdateRequestBody, accountId string) *apierrors.Error {
	return cs.ur.UpdateCitizenByAccountID(ctx, cs.dbconn, models.Citizen{
		Fullname:           userBody.Fullname,
		Phone:              userBody.Phone,
		EmailDispatch:      userBody.EmailDispatch,
		SMSDispatch:        userBody.SMSDispatch,
		WeeklySubscription: userBody.WeeklySubscription,
	}, accountId)
}

func (cs *CitizenService) GetCitizenByNIK(ctx context.Context, nik string) (dtos.CitizenResponseBody, *apierrors.Error) {
	cm, err := cs.ur.GetCitizenByNIK(ctx, cs.dbconn, nik)
	if err != nil {
		return dtos.CitizenResponseBody{}, err
	}

	return dtos.CitizenResponseBody{
		ID:       cm.ID,
		Fullname: cm.Fullname,
		Phone:    cm.Phone,
		NIK:      cm.NIK,
	}, nil
}
