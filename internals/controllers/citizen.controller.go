package controllers

import (
	"errors"
	"log"
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/lib"
	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
	"github.com/daberpro/wargareport-go-backend/internals/middlewares"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type CitizenController struct {
	us *services.CitizenService
	as *services.AccountService
}

func NewCitizenController(us *services.CitizenService, as *services.AccountService) *CitizenController {
	return &CitizenController{
		us: us,
		as: as,
	}
}

func (uc *CitizenController) DeleteCitizen(ctx *gin.Context) {

	var id string
	account, err := middlewares.GetContextAccount(ctx)
	if err != nil {
		log.Println(err.Error.Error())
		ctx.AbortWithStatusJSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	if account.Role == enums.UserRoleCitizen {
		id = account.ID
	}

	if account.Role == enums.UserRoleAdmin {
		id = ctx.Param("id")
	}

	citizen, err := uc.us.GetCitizenByAccountId(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	if err := uc.as.DeleteAccountByID(ctx.Request.Context(), citizen.Account.ID); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Success deleted",
	})
}

func (uc *CitizenController) GetAllCitizens(ctx *gin.Context) {

	citizens, err := uc.us.GetAllCitizens(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    citizens,
	})
}

func (uc *CitizenController) GetCitizen(ctx *gin.Context) {
	account, err := middlewares.GetContextAccount(ctx)
	if err != nil {
		log.Println(err.Error.Error())
		ctx.AbortWithStatusJSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	var id string
	if account.Role == enums.UserRoleCitizen {
		id = account.ID
	}
	if account.Role == enums.UserRoleAdmin {
		id = ctx.Param("id")
	}

	citizen, err := uc.us.GetCitizenByAccountId(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    citizen,
	})
}

func (uc *CitizenController) RegisterNewCitizen(ctx *gin.Context) {

	validatorDefinition := lib.ValidatorDefinition{
		"Fullname": {
			"alias":    "fullname",
			"max":      "citizen fullname cannot be more than 255",
			"required": "citizen fullname ruquired",
		},
		"Phone": {
			"alias": "phone",
			"e164":  "please use valid phone number format",
		},
		"NIK": {
			"alias": "nik",
			"min":   "plase use your KTP identification number, which is 16 digit",
			"max":   "plase use your KTP identification number, which is 16 digit",
		},
	}

	var citizenBody dtos.CitizenRequestBody
	if err := ctx.ShouldBindWith(&citizenBody, binding.JSON); err != nil {
		log.Println(err.Error())
		wrongInputs := lib.GetValidatorError(err, validatorDefinition)
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message:          "Bad request",
			Error:            true,
			ValidationErrors: wrongInputs,
		})
		return
	}

	// ACCOUNT CHECK
	account, accErr := uc.as.GetAccountByEmail(ctx.Request.Context(), citizenBody.Account.Email)
	if accErr != nil && !errors.Is(accErr.Error, apierrors.ErrorAccountNotFound.Error) {
		ctx.JSON(accErr.Code, dtos.Response{
			Message: accErr.Error.Error(),
			Error:   true,
		})
		return
	}

	if account.ID != "" {
		ctx.JSON(http.StatusConflict, dtos.Response{
			Message: "Email or NIK already registered",
			Error:   true,
		})
		return
	}

	// USER CHECK
	citizen, citizenErr := uc.us.GetCitizenByNIK(ctx.Request.Context(), citizenBody.NIK)
	if citizenErr != nil && !errors.Is(citizenErr.Error, apierrors.ErrorCitizenNotFound.Error) {
		ctx.JSON(citizenErr.Code, dtos.Response{
			Message: citizenErr.Error.Error(),
			Error:   true,
		})
		return
	}

	if citizen.ID != "" {
		ctx.JSON(http.StatusConflict, dtos.Response{
			Message: "Email or NIK already registered",
			Error:   true,
		})
		return
	}

	// CREATION

	if err := uc.us.RegisterNewCitizen(ctx.Request.Context(), citizenBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "Citizen created",
	})
}

func (uc *CitizenController) UpdateCitizen(ctx *gin.Context) {

	account, err := middlewares.GetContextAccount(ctx)
	if err != nil {
		log.Println(err.Error.Error())
		ctx.AbortWithStatusJSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	validatorDefinition := lib.ValidatorDefinition{
		"Fullname": {
			"alias": "fullname",
			"max":   "citizen fullname cannot be more than 255",
		},
		"Phone": {
			"alias": "phone",
			"e164":  "please use valid phone number format",
		},
	}

	var citizenBody dtos.CitizenUpdateRequestBody
	if err := ctx.ShouldBindWith(&citizenBody, binding.JSON); err != nil {
		log.Println(err.Error())
		wrongInputs := lib.GetValidatorError(err, validatorDefinition)
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message:          "Bad request",
			Error:            true,
			ValidationErrors: wrongInputs,
		})
		return
	}

	if err := uc.us.UpdateCitizenByAccountID(ctx.Request.Context(), citizenBody, account.ID); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Citizen updated",
	})
}
