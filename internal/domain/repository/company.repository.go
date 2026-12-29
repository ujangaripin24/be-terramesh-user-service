package repository

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	"context"
	"database/sql"
	"log"
)

type CompanyRepository interface {
	CompanyCreate(ctx context.Context, company *entity.Company) (*entity.Company, error)
	ExistByName(ctx context.Context, name string) (bool, error)
}

type postgresCompanyRepository struct {
	db *sql.DB
}

func (r *postgresCompanyRepository) CompanyCreate(ctx context.Context, company *entity.Company) (*entity.Company, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	const query = `
	INSERT INTO tbl_company(
		event_type,
		name,
		address,
		link_location_company,
		latitude,
		longitude,
		instagram,
		tiktok,
		facebook,
		website
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	RETURNING id, event_type, name, address, link_location_company, latitude, longitude, instagram, tiktok, facebook, website
	`
	created := &entity.Company{}
	log.Printf("[company.repository.go] created user: %v", created)

	return created, nil

}

func (r *postgresCompanyRepository) ExistByName(ctx context.Context, name string) (bool, error) {
	if r.db == nil {
		return false, shared.ErrDatabaseUnavailable
	}

	const query = `
	SELECT EXISTS(
		SELECT 1
		FROM tbl_company
		WHERE name = $1
	)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, name).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
