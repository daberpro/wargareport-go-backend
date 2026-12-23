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

type CategoryController struct {
	cs *services.CategoryServices
}

func NewCategoryService(cs *services.CategoryServices) *CategoryController {
	return &CategoryController{
		cs: cs,
	}
}

func (cc *CategoryController) GetAllCategories(ctx *gin.Context) {
	categories, err := cc.cs.GetAllCategories(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    categories,
	})
}

func (cc *CategoryController) GetCategoryById(ctx *gin.Context) {
	id := ctx.Param("id")
	category, err := cc.cs.GetCategoryByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    category,
	})
}

func (cc *CategoryController) AddNewCategory(ctx *gin.Context) {
	var categoryBody dtos.CategoryRequestBody
	if err := ctx.ShouldBindWith(&categoryBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := cc.cs.CreateNewCategory(ctx.Request.Context(), categoryBody); err != nil {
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

func (cc *CategoryController) DeleteCategoryById(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := cc.cs.DeleteCategoryByID(ctx.Request.Context(), id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: fmt.Sprintf("Category with id %s deleted", id),
	})
}

func (cc *CategoryController) UpdateCategoryById(ctx *gin.Context) {
	id := ctx.Param("id")
	var categoryBody dtos.CategoryRequestBody
	if err := ctx.ShouldBindWith(&categoryBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := cc.cs.UpdateCategoryByID(ctx.Request.Context(), categoryBody, id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: fmt.Sprintf("Category with id %s deleted", id),
	})
}
