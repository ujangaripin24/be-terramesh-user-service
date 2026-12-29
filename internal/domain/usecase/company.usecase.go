package usecase

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
	"context"
	"log"
)

type CompanyUsecase interface {
	CompanyCreate(ctx context.Context, input *entity.CreateCompany) (*entity.Company, error)
}

type companyUsecase struct {
	companyRepo repository.CompanyRepository
}

// CompanyCreate implements [CompanyUsecase].
func (c *companyUsecase) CompanyCreate(ctx context.Context, input *entity.CreateCompany) (*entity.Company, error) {
	existingByName, err := c.companyRepo.ExistByName(ctx, input.Name)
	if err != nil {
		return nil, err
	}
	if existingByName {
		return nil, shared.ErrComapnyNameAlreadyExisting
	}

	newCompany := &entity.Company{
		EventType:           entity.EventTypeCompanyCreate,
		Name:                input.Name,
		Address:             input.Address,
		LinkLocationCompany: input.LinkLocationCompany,
		Latitude:            input.Latitude,
		Longitude:           input.Longitude,
		Instagram:           input.Instagram,
		Tiktok:              input.Tiktok,
		Facebook:            input.Facebook,
		Website:             input.Website,
	}

	createCompany, err := c.companyRepo.CompanyCreate(ctx, newCompany)
	if err != nil {
		return nil, err
	}

	log.Printf("[company.usecase.go] create company success: %+v", createCompany)

	return createCompany, nil
}

func NewCompanyUsecase(
	companyRepo repository.CompanyRepository,
) CompanyUsecase {
	return &companyUsecase{
		companyRepo: companyRepo,
	}
}
