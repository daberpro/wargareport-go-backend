package services

import (
	"context"

	"github.com/daberpro/wargareport-go-backend/internals/apierrors"
	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/models"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
)

type AccountService struct {
	ar *repositories.AccountRepository
}

func NewAccountService(ar *repositories.AccountRepository) *AccountService {
	return &AccountService{
		ar: ar,
	}
}

func (as *AccountService) GetAllAccounts(ctx context.Context) (arbs []dtos.AccountResponseBody, er *apierrors.Error) {
	ams, er := as.ar.GetAllAccounts(ctx)
	if er != nil {
		return []dtos.AccountResponseBody{}, er
	}
	arbs = make([]dtos.AccountResponseBody, 0, 20)
	for _, am := range ams {
		arbs = append(arbs, dtos.AccountResponseBody{
			ID:        am.ID,
			Email:     am.Email,
			Role:      am.Role,
			CreatedAt: am.CreatedAt,
			UpdatedAt: am.UpdatedAt,
		})
	}
	return
}

func (as *AccountService) GetAccountById(ctx context.Context, id string) (arb dtos.AccountResponseBody, er *apierrors.Error) {
	am, er := as.ar.GetAccountByID(ctx, id)
	if er != nil {
		return dtos.AccountResponseBody{}, er
	}

	arb = dtos.AccountResponseBody{
		ID:        am.ID,
		Email:     am.Email,
		Role:      am.Role,
		CreatedAt: am.CreatedAt,
		UpdatedAt: am.UpdatedAt,
	}
	return
}

func (as *AccountService) GetAccountWithPasswordByEmail(ctx context.Context, email string) (arb dtos.AccountResponseBody, er *apierrors.Error) {
	am, er := as.ar.GetAccountByEmail(ctx, email)
	if er != nil {
		return dtos.AccountResponseBody{}, er
	}

	arb = dtos.AccountResponseBody{
		ID:        am.ID,
		Email:     am.Email,
		Role:      am.Role,
		CreatedAt: am.CreatedAt,
		UpdatedAt: am.UpdatedAt,
		Password:  am.Password,
	}
	return
}

func (as *AccountService) GetAccountByEmail(ctx context.Context, email string) (arb dtos.AccountResponseBody, er *apierrors.Error) {
	am, er := as.ar.GetAccountByEmail(ctx, email)
	if er != nil {
		return dtos.AccountResponseBody{}, er
	}

	arb = dtos.AccountResponseBody{
		ID:        am.ID,
		Email:     am.Email,
		Role:      am.Role,
		CreatedAt: am.CreatedAt,
		UpdatedAt: am.UpdatedAt,
	}
	return
}

func (as *AccountService) RegisterNewAccount(ctx context.Context, accountBody dtos.AccountRequestBody) (string, *apierrors.Error) {
	return as.ar.Create(ctx, models.Account{
		Email:    accountBody.Email,
		Role:     accountBody.Role,
		Password: accountBody.Password,
	})
}

func (as *AccountService) DeleteAccountByID(ctx context.Context, id string) *apierrors.Error {
	return as.ar.DeleteAccountByID(ctx, id)
}

func (as *AccountService) UpdateAccountByID(ctx context.Context, accountBody dtos.AccountRequestBody, id string) *apierrors.Error {
	return as.ar.UpdateAccountByID(ctx, accountBody, id)
}
