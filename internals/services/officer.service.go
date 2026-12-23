package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type OfficerService struct {
	or *repositories.OfficerRepository
}

func NewOfficerServices(or *repositories.OfficerRepository) *OfficerService {
	return &OfficerService{
		or: or,
	}
}

func (os *OfficerService) GetAllOfficers(ctx context.Context) (orbs []dtos.OfficerResponseBody, er *apierrors.Error) {
	oms, er := os.or.GetAllOfficers(ctx)
	if er != nil {
		return []dtos.OfficerResponseBody{}, er
	}

	orbs = make([]dtos.OfficerResponseBody, 0, 20)
	for _, om := range oms {
		orbs = append(orbs, dtos.OfficerResponseBody{
			ID: om.ID,
			Account: dtos.AccountResponseBody{
				ID:        om.Account.ID,
				Email:     om.Account.Email,
				Role:      om.Account.Role,
				CreatedAt: om.Account.CreatedAt,
				UpdatedAt: om.Account.UpdatedAt,
			},
			Fullname: om.Fullname,
			Agency: dtos.AgencyResponseBody{
				ID:              om.Agency.ID,
				Name:            om.Agency.Name,
				Jurisdiction:    om.Agency.Jurisdiction,
				Hotline:         om.Agency.Hotline,
				Email:           om.Agency.Email,
				Address:         om.Agency.Address,
				AvgResponseTime: om.Agency.AvgResponseTime,
				CreatedAt:       om.Agency.CreatedAt,
				UpdatedAt:       om.Agency.UpdatedAt,
			},
			BadgeNumber: om.BadgeNumber,
			Division:    om.Division,
		})
	}
	return
}

func (os *OfficerService) GetOfficerByID(ctx context.Context, id string) (orb dtos.OfficerResponseBody, er *apierrors.Error) {
	om, er := os.or.GetOfficerByID(ctx, id)
	if er != nil {
		return dtos.OfficerResponseBody{}, er
	}

	orb = dtos.OfficerResponseBody{
		ID: om.ID,
		Account: dtos.AccountResponseBody{
			ID:        om.Account.ID,
			Email:     om.Account.Email,
			Role:      om.Account.Role,
			CreatedAt: om.Account.CreatedAt,
			UpdatedAt: om.Account.UpdatedAt,
		},
		Fullname: om.Fullname,
		Agency: dtos.AgencyResponseBody{
			ID:              om.Agency.ID,
			Name:            om.Agency.Name,
			Jurisdiction:    om.Agency.Jurisdiction,
			Hotline:         om.Agency.Hotline,
			Email:           om.Agency.Email,
			Address:         om.Agency.Address,
			AvgResponseTime: om.Agency.AvgResponseTime,
			CreatedAt:       om.Agency.CreatedAt,
			UpdatedAt:       om.Agency.UpdatedAt,
		},
		BadgeNumber: om.BadgeNumber,
		Division:    om.Division,
	}
	return
}

func (os *OfficerService) UpdateOfficerByID(ctx context.Context, officerBody dtos.OfficerRequestBody, id string) *apierrors.Error {
	return os.or.UpdateOfficerByID(ctx, officerBody, id)
}

func (os *OfficerService) AddNewOfficer(ctx context.Context, officerBody dtos.OfficerRequestBody) *apierrors.Error {
	return os.or.CreateOfficer(ctx, officerBody)
}

func (os *OfficerService) DeleteOfficerByID(ctx context.Context, id string) *apierrors.Error {
	return os.or.DeleteOfficerByID(ctx, id)
}
