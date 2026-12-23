package controllers

import (
	"log"
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type ReportController struct {
	rs *services.ReportServices
}

func NewReportController(rs *services.ReportServices) *ReportController {
	return &ReportController{
		rs: rs,
	}
}

func (rc *ReportController) AddNewReport(ctx *gin.Context) {
	var reportBody dtos.ReportRequestBody
	if err := ctx.ShouldBindWith(&reportBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
	}
	if err := rc.rs.AddNewReport(ctx.Request.Context(), reportBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Success create new report",
	})

}

func (rc *ReportController) GetAllReports(ctx *gin.Context) {
	reports, err := rc.rs.GetAllReports(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    reports,
	})
}

func (rc *ReportController) GetReportById(ctx *gin.Context) {
	id := ctx.Param("id")
	report, err := rc.rs.GetReportByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    report,
	})
}

func (rc *ReportController) F(ctx *gin.Context) {
	id := ctx.Param("id")
	var statusBody dtos.ReportStatusRequestBody
	if err := ctx.ShouldBindWith(&statusBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
	}

	if err := rc.rs.UpdateReportByID(ctx.Request.Context(), statusBody, id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Success update report",
	})
}
