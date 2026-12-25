package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type CitizenService struct {
	ur *repositories.CitizenRepository
}

func NewCitizenService(ur *repositories.CitizenRepository) *CitizenService {
	return &CitizenService{
		ur: ur,
	}
}

func (cs *CitizenService) GetAllCitizens(ctx context.Context) (crbs []dtos.CitizenResponseBody, er *apierrors.Error) {
	cms, er := cs.ur.GetAllCitizens(ctx)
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

func (cs *CitizenService) GetCitizenByID(ctx context.Context, id string) (urb dtos.CitizenResponseBody, er *apierrors.Error) {
	cm, er := cs.ur.GetCitizenByID(ctx, id)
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

func (cs *CitizenService) DeleteCitizenByID(ctx context.Context, id string) *apierrors.Error {
	return cs.ur.DeleteCitizenByID(ctx, id)
}

func (cs *CitizenService) RegisterNewCitizen(ctx context.Context, userBody dtos.CitizenRequestBody) *apierrors.Error {
	return cs.ur.CreateCitizen(ctx, models.Citizen{
		Account: models.Account{
			ID: userBody.Account.ID,
		},
		Fullname: userBody.Fullname,
		Phone:    userBody.Phone,
		NIK:      userBody.NIK,
	})
}

func (cs *CitizenService) UpdateCitizenByID(ctx context.Context, userBody dtos.CitizenUpdateRequestBody, id string) *apierrors.Error {
	return cs.ur.UpdateCitizenByID(ctx, models.Citizen{
		Fullname:           userBody.Fullname,
		Phone:              userBody.Phone,
		EmailDispatch:      userBody.EmailDispatch,
		SMSDispatch:        userBody.SMSDispatch,
		WeeklySubscription: userBody.WeeklySubscription,
	}, id)
}

func (cs *CitizenService) GetCitizenByNIK(ctx context.Context, nik string) (dtos.CitizenResponseBody, *apierrors.Error) {
	cm, err := cs.ur.GetCitizenByNIK(ctx, nik)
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
