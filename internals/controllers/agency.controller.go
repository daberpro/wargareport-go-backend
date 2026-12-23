package controllers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type AgencyController struct {
	as *services.AgencyService
}

func NewAgencyController(as *services.AgencyService) *AgencyController {
	return &AgencyController{
		as: as,
	}
}

func (ac *AgencyController) GetAllAgencies(ctx *gin.Context) {
	agencies, err := ac.as.GetAllAgencies(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    agencies,
	})
}

func (ac *AgencyController) GetAgencyById(ctx *gin.Context) {
	id := ctx.Param("id")
	agency, err := ac.as.GetAgencyByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    agency,
	})
}

func (ac *AgencyController) DeleteAgencyByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := ac.as.DeleteAgencyByID(ctx.Request.Context(), id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: fmt.Sprintf("Agency with id %s deleted", id),
	})
}

func (ac *AgencyController) AddNewAgency(ctx *gin.Context) {
	var agencyBody dtos.AgencyRequestBody
	if err := ctx.ShouldBindWith(&agencyBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := ac.as.AddNewAgency(ctx.Request.Context(), agencyBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Agency added",
	})
}

func (ac *AgencyController) UpdateAgencyByID(ctx *gin.Context) {
	id := ctx.Param("id")
	var agencyBody dtos.AgencyRequestBody
	if err := ctx.ShouldBindWith(&agencyBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := ac.as.UpdateAgencyByID(ctx.Request.Context(), agencyBody, id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: fmt.Sprintf("Agency with id %s updated", id),
	})
}
