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

type OfficerController struct {
	os *services.OfficerService
}

func NewOfficerController(os *services.OfficerService) *OfficerController {
	return &OfficerController{
		os: os,
	}
}

func (oc *OfficerController) AddNewOfficer(ctx *gin.Context) {
	var officerBody dtos.OfficerRequestBody
	if err := ctx.ShouldBindWith(&officerBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := oc.os.AddNewOfficer(ctx.Request.Context(), officerBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "officer added",
	})
}

func (oc *OfficerController) DeleteOfficerById(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := oc.os.DeleteOfficerByID(ctx.Request.Context(), id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: fmt.Sprintf("officer with id %s deleted", id),
	})
}

func (oc *OfficerController) GetAllOfficers(ctx *gin.Context) {
	officers, err := oc.os.GetAllOfficers(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Ok",
		Data:    officers,
	})

}

func (oc *OfficerController) GetOfficerById(ctx *gin.Context) {
	id := ctx.Param("id")
	officer, err := oc.os.GetOfficerByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Ok",
		Data:    officer,
	})

}

func (oc *OfficerController) UpdateOfficerById(ctx *gin.Context) {
	id := ctx.Param("id")
	var officerBody dtos.OfficerRequestBody
	if err := ctx.ShouldBindWith(&officerBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := oc.os.UpdateOfficerByID(ctx.Request.Context(), officerBody, id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "officer updated",
	})
}
