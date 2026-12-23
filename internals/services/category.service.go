package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type CategoryServices struct {
	cr *repositories.CategoryRepository
}

func NewCategoryService(cr *repositories.CategoryRepository) *CategoryServices {
	return &CategoryServices{
		cr: cr,
	}
}

func (cs *CategoryServices) GetCategoryByID(ctx context.Context, id string) (crb dtos.CategoryResponseBody, er *apierrors.Error) {
	cm, er := cs.cr.GetCategoryByID(ctx, id)
	if er != nil {
		return dtos.CategoryResponseBody{}, er
	}

	crb = dtos.CategoryResponseBody{
		ID:   cm.ID,
		Name: cm.Name,
		Agency: dtos.AgencyResponseBody{
			ID:              cm.Agency.ID,
			Name:            cm.Agency.Name,
			Jurisdiction:    cm.Agency.Jurisdiction,
			Hotline:         cm.Agency.Hotline,
			Email:           cm.Agency.Email,
			Address:         cm.Agency.Address,
			AvgResponseTime: cm.Agency.AvgResponseTime,
			CreatedAt:       cm.Agency.CreatedAt,
			UpdatedAt:       cm.Agency.UpdatedAt,
		},
		SLA:       cm.SLA,
		Label:     cm.Label,
		Hint:      cm.Hint,
		CreatedAt: cm.CreatedAt,
		UpdatedAt: cm.UpdatedAt,
	}
	return
}

func (cs *CategoryServices) GetAllCategories(ctx context.Context) (crbs []dtos.CategoryResponseBody, er *apierrors.Error) {
	cms, er := cs.cr.GetAllCategories(ctx)
	if er != nil {
		return []dtos.CategoryResponseBody{}, er
	}

	crbs = make([]dtos.CategoryResponseBody, 0, 20)
	for _, cm := range cms {
		crbs = append(crbs, dtos.CategoryResponseBody{
			ID:   cm.ID,
			Name: cm.Name,
			Agency: dtos.AgencyResponseBody{
				ID:              cm.Agency.ID,
				Name:            cm.Agency.Name,
				Jurisdiction:    cm.Agency.Jurisdiction,
				Hotline:         cm.Agency.Hotline,
				Email:           cm.Agency.Email,
				Address:         cm.Agency.Address,
				AvgResponseTime: cm.Agency.AvgResponseTime,
				CreatedAt:       cm.Agency.CreatedAt,
				UpdatedAt:       cm.Agency.UpdatedAt,
			},
			SLA:       cm.SLA,
			Label:     cm.Label,
			Hint:      cm.Hint,
			CreatedAt: cm.CreatedAt,
			UpdatedAt: cm.UpdatedAt,
		})
	}
	return

}

func (cs *CategoryServices) UpdateCategoryByID(ctx context.Context, categoryBody dtos.CategoryRequestBody, id string) *apierrors.Error {
	return cs.cr.UpdateCategoryByID(ctx, categoryBody, id)
}

func (cs *CategoryServices) DeleteCategoryByID(ctx context.Context, id string) *apierrors.Error {
	return cs.cr.DeleteCategoryByID(ctx, id)
}

func (cs *CategoryServices) CreateNewCategory(ctx context.Context, categoryBody dtos.CategoryRequestBody) *apierrors.Error {
	return cs.cr.CreateCategory(ctx, categoryBody)
}
