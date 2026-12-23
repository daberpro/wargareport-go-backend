package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type EvidenceService struct {
	er *repositories.EvidenceRepository
}

func NewEvidenceService(er *repositories.EvidenceRepository) *EvidenceService {
	return &EvidenceService{
		er: er,
	}
}

func (es *EvidenceService) AddNewEvidence(ctx context.Context, evidenceBody dtos.EvidenceRequestBody, reportID string) *apierrors.Error {
	return es.er.CreateEvidence(ctx, evidenceBody, reportID)
}

func (es *EvidenceService) DeleteEvidenceByID(ctx context.Context, id string) *apierrors.Error {
	return es.er.DeleteEvidenceByID(ctx, id)
}
