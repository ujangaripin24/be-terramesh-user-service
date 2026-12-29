package usecase

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
	"context"
	"log"
	"strings"
)

type CompanyUsecase interface {
	CompanyCreate(ctx context.Context, input *entity.CreateCompany) (*entity.Company, error)
}

type companyUsecase struct {
	companyRepo repository.CompanyRepository
}

// CompanyCreate implements [CompanyUsecase].
func (c *companyUsecase) CompanyCreate(ctx context.Context, input *entity.CreateCompany) (*entity.Company, error) {
	cleanName := strings.TrimSpace(input.Name)

	existingByName, err := c.companyRepo.ExistByName(ctx, cleanName)
	if err != nil {
		return nil, err
	}
	if existingByName {
		return nil, shared.ErrComapnyNameAlreadyExisting
	}

	newCompany := &entity.Company{
		EventType:           entity.EventTypeCompanyCreate,
		Name:                cleanName,
		Address:             strings.TrimSpace(input.Address),
		LinkLocationCompany: strings.TrimSpace(input.LinkLocationCompany),
		Latitude:            input.Latitude,
		Longitude:           input.Longitude,
		Instagram:           strings.TrimSpace(input.Instagram),
		Tiktok:              strings.TrimSpace(input.Tiktok),
		Facebook:            strings.TrimSpace(input.Facebook),
		Website:             strings.TrimSpace(input.Website),
	}

	createdCompany, err := c.companyRepo.CompanyCreate(ctx, newCompany)
	if err != nil {
		return nil, err
	}

	log.Printf("[company.usecase.go] create company success: %+v", createdCompany)

	return createdCompany, nil
}

func NewCompanyUsecase(
	companyRepo repository.CompanyRepository,
) CompanyUsecase {
	return &companyUsecase{
		companyRepo: companyRepo,
	}
}
