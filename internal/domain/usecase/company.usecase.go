package usecase

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
	"context"
	"strings"
)

type CompanyUsecase interface {
	Create(ctx context.Context, input *entity.CreateCompanyInput) (*entity.Company, error)
	GetAll(ctx context.Context, query shared.ListQuery) (*entity.PaginatedCompanies, error)
	GetByID(ctx context.Context, companyUUID string) (*entity.Company, error)
	Update(ctx context.Context, companyUUID string, input *entity.UpdateCompanyInput) (*entity.Company, error)
	Delete(ctx context.Context, companyUUID string) error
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

func (u *companyUsecase) Create(ctx context.Context, input *entity.CreateCompanyInput) (*entity.Company, error) {
	cleanName := strings.TrimSpace(input.Name)

	exists, err := u.companyRepo.ExistsByName(ctx, cleanName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, shared.ErrCompanyNameAlreadyExists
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

	return u.companyRepo.Create(ctx, newCompany)
}

func (u *companyUsecase) GetAll(ctx context.Context, query shared.ListQuery) (*entity.PaginatedCompanies, error) {
	normalizedQuery, valErr := query.Normalize()
	if valErr != nil {
		return nil, valErr
	}

	return u.companyRepo.FindAll(ctx, normalizedQuery)
}

func (u *companyUsecase) GetByID(ctx context.Context, companyUUID string) (*entity.Company, error) {
	cleanID := strings.TrimSpace(companyUUID)
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidCompanyUUID
	}

	return u.companyRepo.FindByID(ctx, cleanID)
}

func (u *companyUsecase) Update(ctx context.Context, companyUUID string, input *entity.UpdateCompanyInput) (*entity.Company, error) {
	cleanID := strings.TrimSpace(companyUUID)
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidCompanyUUID
	}

	if _, err := u.companyRepo.FindByID(ctx, cleanID); err != nil {
		return nil, err
	}

	cleanName := strings.TrimSpace(input.Name)
	duplicateName, err := u.companyRepo.ExistsByNameExceptID(ctx, cleanName, cleanID)
	if err != nil {
		return nil, err
	}
	if duplicateName {
		return nil, shared.ErrCompanyNameAlreadyExists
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

	return u.companyRepo.Update(ctx, cleanID, companyToUpdate)
}

func (u *companyUsecase) Delete(ctx context.Context, companyUUID string) error {
	cleanID := strings.TrimSpace(companyUUID)
	if !shared.IsValidUUID(cleanID) {
		return shared.ErrInvalidCompanyUUID
	}

	return u.companyRepo.Delete(ctx, cleanID)
}
