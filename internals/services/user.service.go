package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type UserService struct {
	ur *repositories.UserRepository
}

func NewUserService(ur *repositories.UserRepository) *UserService {
	return &UserService{
		ur: ur,
	}
}

func (us *UserService) GetAllUsers(ctx context.Context) (urbs []dtos.UserResponseBody, er *apierrors.Error) {
	ums, er := us.ur.GetAllUsers(ctx)
	if er != nil {
		return []dtos.UserResponseBody{}, er
	}

	urbs = make([]dtos.UserResponseBody, 0, 20)
	for _, um := range ums {
		urbs = append(urbs, dtos.UserResponseBody{
			ID: um.ID,
			Account: dtos.AccountResponseBody{
				ID:        um.Account.ID,
				Email:     um.Account.Email,
				Role:      um.Account.Role,
				Avatar:    um.Account.Avatar,
				CreatedAt: um.Account.CreatedAt,
				UpdatedAt: um.Account.UpdatedAt,
			},
			Fullname:           um.Fullname,
			Phone:              um.Phone,
			NIK:                um.NIK,
			EmailDispatch:      um.EmailDispatch,
			SMSDispatch:        um.SMSDispatch,
			WeeklySubscription: um.WeeklySubscription,
			UpdatedAt:          um.UpdatedAt,
		})
	}
	return
}

func (us *UserService) GetUserByID(ctx context.Context, id string) (urb dtos.UserResponseBody, er *apierrors.Error) {
	um, er := us.ur.GetUserByID(ctx, id)
	if er != nil {
		return dtos.UserResponseBody{}, er
	}

	urb = dtos.UserResponseBody{
		ID: um.ID,
		Account: dtos.AccountResponseBody{
			ID:        um.Account.ID,
			Email:     um.Account.Email,
			Role:      um.Account.Role,
			Avatar:    um.Account.Avatar,
			CreatedAt: um.Account.CreatedAt,
			UpdatedAt: um.Account.UpdatedAt,
		},
		Fullname:           um.Fullname,
		Phone:              um.Phone,
		NIK:                um.NIK,
		EmailDispatch:      um.EmailDispatch,
		SMSDispatch:        um.SMSDispatch,
		WeeklySubscription: um.WeeklySubscription,
		UpdatedAt:          um.UpdatedAt,
	}

	return
}

func (us *UserService) DeleteUserByID(ctx context.Context, id string) *apierrors.Error {
	return us.ur.DeleteUserByID(ctx, id)
}

func (us *UserService) RegisterNewUser(ctx context.Context, userBody dtos.UserRequestBody) *apierrors.Error {
	return us.ur.CreateUser(ctx, models.User{
		Account: models.Account{
			ID: userBody.Account.ID,
		},
		Fullname: userBody.Fullname,
		Phone:    userBody.Phone,
		NIK:      userBody.NIK,
	})
}

func (us *UserService) UpdateUserByID(ctx context.Context, userBody dtos.UserUpdateRequestBody, id string) *apierrors.Error {
	return us.ur.UpdateUserByID(ctx, models.User{
		Fullname:           userBody.Fullname,
		Phone:              userBody.Phone,
		EmailDispatch:      userBody.EmailDispatch,
		SMSDispatch:        userBody.SMSDispatch,
		WeeklySubscription: userBody.WeeklySubscription,
	}, id)
}

func (us *UserService) GetUserByNIK(ctx context.Context, nik string) (dtos.UserResponseBody, *apierrors.Error) {
	um, err := us.ur.GetUserByNIK(ctx, nik)
	if err != nil {
		return dtos.UserResponseBody{}, err
	}

	return dtos.UserResponseBody{
		ID:       um.ID,
		Fullname: um.Fullname,
		Phone:    um.Phone,
		NIK:      um.NIK,
	}, nil
}
