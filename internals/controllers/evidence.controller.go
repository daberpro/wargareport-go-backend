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

type EvidenceController struct {
	es *services.EvidenceService
}

func NewEvidenceController(es *services.EvidenceService) *EvidenceController {
	return &EvidenceController{
		es: es,
	}
}

func (ec *EvidenceController) AddNewEvidence(ctx *gin.Context) {
	reportId := ctx.Param("reportId")
	var evidenceBody dtos.EvidenceRequestBody
	if err := ctx.ShouldBindWith(&evidenceBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := ec.es.AddNewEvidence(ctx.Request.Context(), evidenceBody, reportId); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "evidence added",
	})
}

func (ec *EvidenceController) DeleteEvidenceById(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := ec.es.DeleteEvidenceByID(ctx.Request.Context(), id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: fmt.Sprintf("evidence with id %s deleted", id),
	})
}
