package controllers

import (
	"errors"
	"log"
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/lib"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type UserController struct {
	us *services.UserService
	as *services.AccountService
}

func NewUserController(us *services.UserService, as *services.AccountService) *UserController {
	return &UserController{
		us: us,
		as: as,
	}
}

func (uc *UserController) DeleteUserById(ctx *gin.Context) {
	id := ctx.Param("id")

	user, err := uc.us.GetUserByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	if err := uc.as.DeleteAccountByID(ctx.Request.Context(), user.Account.ID); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Success delete user",
	})
}

func (uc *UserController) GetAllUsers(ctx *gin.Context) {
	users, err := uc.us.GetAllUsers(ctx.Request.Context())
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    users,
	})
}

func (uc *UserController) GetUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	user, err := uc.us.GetUserByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    user,
	})
}

func (uc *UserController) RegisterNewUser(ctx *gin.Context) {

	validatorDefinition := lib.ValidatorDefinition{
		"Fullname": {
			"alias":    "fullname",
			"max":      "user fullname cannot be more than 255",
			"required": "user fullname cannot be more than 255",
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

	var userBody dtos.UserRequestBody
	if err := ctx.ShouldBindWith(&userBody, binding.JSON); err != nil {
		log.Println(err.Error())
		wrongInputs := lib.GetValidatorError(err, validatorDefinition)
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message:          "Bad request",
			Error:            true,
			ValidationErrors: wrongInputs,
		})
		return
	}

	// ACCOUNT CHECK
	account, accErr := uc.as.GetAccountByEmail(ctx.Request.Context(), userBody.Account.Email)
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
	user, userErr := uc.us.GetUserByNIK(ctx.Request.Context(), userBody.NIK)
	if userErr != nil && !errors.Is(userErr.Error, apierrors.ErrorUserNotFound.Error) {
		ctx.JSON(userErr.Code, dtos.Response{
			Message: userErr.Error.Error(),
			Error:   true,
		})
		return
	}

	if user.ID != "" {
		ctx.JSON(http.StatusConflict, dtos.Response{
			Message: "Email or NIK already registered",
			Error:   true,
		})
		return
	}

	// CREATION
	accountId, creationAccErr := uc.as.RegisterNewAccount(ctx, userBody.Account)
	if creationAccErr != nil {
		ctx.JSON(creationAccErr.Code, dtos.Response{
			Message: creationAccErr.Error.Error(),
			Error:   true,
		})
		return
	}

	userBody.Account.ID = accountId
	if err := uc.us.RegisterNewUser(ctx.Request.Context(), userBody); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "User created",
	})
}

func (uc *UserController) UpdateUserById(ctx *gin.Context) {

	validatorDefinition := lib.ValidatorDefinition{
		"Fullname": {
			"alias": "fullname",
			"max":   "user fullname cannot be more than 255",
		},
		"Phone": {
			"alias": "phone",
			"e164":  "please use valid phone number format",
		},
	}

	id := ctx.Param("id")
	var userBody dtos.UserUpdateRequestBody
	if err := ctx.ShouldBindWith(&userBody, binding.JSON); err != nil {
		log.Println(err.Error())
		wrongInputs := lib.GetValidatorError(err, validatorDefinition)
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message:          "Bad request",
			Error:            true,
			ValidationErrors: wrongInputs,
		})
		return
	}
	if err := uc.us.UpdateUserByID(ctx.Request.Context(), userBody, id); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "User updated",
	})
}
