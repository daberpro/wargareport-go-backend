package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type AgencyService struct {
	ar *repositories.AgencyRepository
}

func NewAgencyService(ar *repositories.AgencyRepository) *AgencyService {
	return &AgencyService{
		ar: ar,
	}
}

func (as *AgencyService) GetAgencyByID(ctx context.Context, id string) (ab dtos.AgencyResponseBody, er *apierrors.Error) {
	am, er := as.ar.GetAgencyByID(ctx, id)
	if er != nil {
		return dtos.AgencyResponseBody{}, er
	}

	ab = dtos.AgencyResponseBody{
		ID:              am.ID,
		Name:            am.Name,
		Jurisdiction:    am.Jurisdiction,
		Hotline:         am.Hotline,
		Email:           am.Email,
		Address:         am.Address,
		AvgResponseTime: am.AvgResponseTime,
		CreatedAt:       am.CreatedAt,
		UpdatedAt:       am.UpdatedAt,
	}
	return
}

func (as *AgencyService) GetAllAgencies(ctx context.Context) (abs []dtos.AgencyResponseBody, er *apierrors.Error) {
	ams, er := as.ar.GetAllAgencies(ctx)
	if er != nil {
		return []dtos.AgencyResponseBody{}, er
	}

	abs = make([]dtos.AgencyResponseBody, 0, 20)
	for _, am := range ams {
		abs = append(abs, dtos.AgencyResponseBody{
			ID:              am.ID,
			Name:            am.Name,
			Jurisdiction:    am.Jurisdiction,
			Hotline:         am.Hotline,
			Email:           am.Email,
			Address:         am.Address,
			AvgResponseTime: am.AvgResponseTime,
			CreatedAt:       am.CreatedAt,
			UpdatedAt:       am.UpdatedAt,
		})
	}
	return
}

func (as *AgencyService) RegisterNewAgency(ctx context.Context, agencyBody dtos.AgencyRequestBody) *apierrors.Error {
	return as.ar.CreateAgency(ctx, agencyBody)
}

func (as *AgencyService) DeleteAgencyByID(ctx context.Context, id string) *apierrors.Error {
	return as.ar.DeleteAgencyByID(ctx, id)
}

func (as *AgencyService) UpdateAgencyByID(ctx context.Context, agencyBody dtos.AgencyRequestBody, id string) *apierrors.Error {
	return as.ar.UpdateAgencyByID(ctx, agencyBody, id)
}
