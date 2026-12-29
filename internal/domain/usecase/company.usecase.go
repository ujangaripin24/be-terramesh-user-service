package usecase

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
	"context"
	"fmt"
	"strings"
)

type CompanyUsecase interface {
	CompanyCreate(ctx context.Context, input *entity.CreateCompany) (*entity.Company, error)
	CompanyGetByID(ctx context.Context, companyUUID string) (*entity.Company, error)
	CompanyGetAll(ctx context.Context, filter entity.GetAllCompaniesFilter) (*entity.PaginatedCompanies, error)
	CompanyUpdate(ctx context.Context, companyUUID string, input *entity.UpdateCompany) (*entity.Company, error)
	CompanyDelete(ctx context.Context, companyUUID string) error
}

type companyUsecase struct {
	companyRepo repository.CompanyRepository
}

func NewCompanyUsecase(
	companyRepo repository.CompanyRepository,
) CompanyUsecase {
	return &companyUsecase{
		companyRepo: companyRepo,
	}
}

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

	return c.companyRepo.CompanyCreate(ctx, newCompany)
}

func (c *companyUsecase) CompanyGetByID(ctx context.Context, companyUUID string) (*entity.Company, error) {
	cleanID := strings.TrimSpace(companyUUID)
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidCompanyUUID
	}

	return c.companyRepo.FindByID(ctx, cleanID)
}

func (c *companyUsecase) CompanyGetAll(ctx context.Context, filter entity.GetAllCompaniesFilter) (*entity.PaginatedCompanies, error) {
	if filter.Page <= 0 {
		filter.Page = DefaultPaginationPage
	}
	if filter.Size <= 0 {
		filter.Size = DefaultPaginationSize
	}
	if filter.Size > MaxPaginationSize {
		return nil, shared.NewValidationError([]shared.ValidationFieldError{
			{
				Field:   "size",
				Message: fmt.Sprintf("size maksimal %d data per halaman", MaxPaginationSize),
			},
		})
	}

	cleanFilter := strings.ToLower(strings.TrimSpace(filter.Filter))
	if cleanFilter == "" {
		cleanFilter = entity.SortFilterNews
	}
	if cleanFilter != entity.SortFilterNews && cleanFilter != entity.SortFilterOlds {
		return nil, shared.NewValidationError([]shared.ValidationFieldError{
			{
				Field:   "filter",
				Message: "filter harus bernilai 'news' (terbaru) atau 'olds' (terlama)",
			},
		})
	}

	filter.Filter = cleanFilter
	filter.Search = strings.TrimSpace(filter.Search)

	return c.companyRepo.FindAll(ctx, filter)
}

func (c *companyUsecase) CompanyUpdate(ctx context.Context, companyUUID string, input *entity.UpdateCompany) (*entity.Company, error) {
	cleanID := strings.TrimSpace(companyUUID)
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidCompanyUUID
	}

	if _, err := c.companyRepo.FindByID(ctx, cleanID); err != nil {
		return nil, err
	}

	cleanName := strings.TrimSpace(input.Name)
	duplicateName, err := c.companyRepo.ExistByNameExceptID(ctx, cleanName, cleanID)
	if err != nil {
		return nil, err
	}
	if duplicateName {
		return nil, shared.ErrComapnyNameAlreadyExisting
	}

	companyToUpdate := &entity.Company{
		ID:                  cleanID,
		EventType:           entity.EventTypeCompanyUpdate,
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

	return c.companyRepo.CompanyUpdate(ctx, cleanID, companyToUpdate)
}

func (c *companyUsecase) CompanyDelete(ctx context.Context, companyUUID string) error {
	cleanID := strings.TrimSpace(companyUUID)
	if !shared.IsValidUUID(cleanID) {
		return shared.ErrInvalidCompanyUUID
	}

	return c.companyRepo.CompanyDelete(ctx, cleanID)
}
