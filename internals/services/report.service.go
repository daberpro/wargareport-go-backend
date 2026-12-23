package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type ReportServices struct {
	rr *repositories.ReportRepository
}

func NewReportService(rr *repositories.ReportRepository) *ReportServices {
	return &ReportServices{
		rr: rr,
	}
}

func (rs *ReportServices) AddNewReport(ctx context.Context, reportBody dtos.ReportRequestBody) *apierrors.Error {
	return rs.rr.CreateReport(ctx, reportBody)
}

func (rs *ReportServices) GetAllReports(ctx context.Context) (rrbs []dtos.ReportResponseBody, err *apierrors.Error) {
	rms, err := rs.rr.GetAllReports(ctx)
	if err != nil {
		return []dtos.ReportResponseBody{}, err
	}

	rrbs = make([]dtos.ReportResponseBody, 0, 20)
	for _, rm := range rms {
		rrbs = append(rrbs, dtos.ReportResponseBody{
			ID:       rm.ID,
			Title:    rm.Title,
			Details:  rm.Details,
			IsAnon:   rm.IsAnon,
			District: rm.District,
			Street:   rm.Street,
			Coordinate: dtos.Coordinate{
				Lat:  rm.Coordinate.P.X,
				Long: rm.Coordinate.P.Y,
			},
			EmailAlert:   rm.EmailAlert,
			SMSAlert:     rm.SMSAlert,
			ReportStatus: rm.ReportStatus,
			CreatedAt:    rm.CreatedAt,
			UpdatedAt:    rm.UpdatedAt,
			Category: dtos.CategoryResponseBody{
				ID:    rm.Category.ID,
				Name:  rm.Category.Name,
				Label: rm.Category.Label,
				SLA:   rm.Category.SLA,
				Agency: dtos.AgencyResponseBody{
					ID:              rm.Category.Agency.ID,
					Name:            rm.Category.Agency.Name,
					AvgResponseTime: rm.Category.Agency.AvgResponseTime,
				},
			},
			User: dtos.UserResponseBody{
				ID:       rm.User.ID,
				Fullname: rm.User.Fullname,
				Avatar:   rm.User.Avatar,
				Account: dtos.AccountResponseBody{
					Email: rm.User.Account.Email,
				},
			},
			Priority: rm.Priority,
			Officer:  &dtos.OfficerResponseBody{},
		})
	}

	return

}

func (rs *ReportServices) GetReportByID(ctx context.Context, id string) (rrb dtos.ReportResponseBody, err *apierrors.Error) {
	rm, err := rs.rr.GetReportByID(ctx, id)
	if err != nil {
		return dtos.ReportResponseBody{}, err
	}
	rrb = dtos.ReportResponseBody{
		ID:       rm.ID,
		Title:    rm.Title,
		Details:  rm.Details,
		IsAnon:   rm.IsAnon,
		District: rm.District,
		Street:   rm.Street,
		Coordinate: dtos.Coordinate{
			Lat:  rm.Coordinate.P.X,
			Long: rm.Coordinate.P.Y,
		},
		EmailAlert:   rm.EmailAlert,
		SMSAlert:     rm.SMSAlert,
		ReportStatus: rm.ReportStatus,
		CreatedAt:    rm.CreatedAt,
		UpdatedAt:    rm.UpdatedAt,
		Category: dtos.CategoryResponseBody{
			ID:    rm.Category.ID,
			Name:  rm.Category.Name,
			Label: rm.Category.Label,
			SLA:   rm.Category.SLA,
			Agency: dtos.AgencyResponseBody{
				ID:              rm.Category.Agency.ID,
				Name:            rm.Category.Agency.Name,
				AvgResponseTime: rm.Category.Agency.AvgResponseTime,
			},
		},
		User: dtos.UserResponseBody{
			ID:       rm.User.ID,
			Fullname: rm.User.Fullname,
			Avatar:   rm.User.Avatar,
			Account: dtos.AccountResponseBody{
				Email: rm.User.Account.Email,
			},
		},
		Priority: rm.Priority,
		Officer:  &dtos.OfficerResponseBody{},
	}
	return
}

func (rs *ReportServices) UpdateReportByID(ctx context.Context, statusBody dtos.ReportStatusRequestBody, id string) *apierrors.Error {
	return rs.rr.UpdateReportByID(ctx, id, statusBody)
}
