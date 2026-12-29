package repository

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	messagebroker "be-terramesh-user-service/internal/shared/message-broker"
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

func NewPostgresCompanyRepository(db *sql.DB) CompanyRepository {
	return &postgresCompanyRepository{db: db}
}

func (r *postgresCompanyRepository) CompanyCreate(ctx context.Context, company *entity.Company) (*entity.Company, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	const query = `
		INSERT INTO tbl_company (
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
		RETURNING
			id,
			event_type,
			name,
			address,
			COALESCE(link_location_company, ''),
			COALESCE(latitude, 0),
			COALESCE(longitude, 0),
			COALESCE(instagram, ''),
			COALESCE(tiktok, ''),
			COALESCE(facebook, ''),
			COALESCE(website, ''),
			created_at,
			updated_at
	`

	created := &entity.Company{}
	err := exec.QueryRowContext(
		ctx,
		query,
		company.EventType,
		company.Name,
		company.Address,
		company.LinkLocationCompany,
		company.Latitude,
		company.Longitude,
		company.Instagram,
		company.Tiktok,
		company.Facebook,
		company.Website,
	).Scan(
		&created.ID,
		&created.EventType,
		&created.Name,
		&created.Address,
		&created.LinkLocationCompany,
		&created.Latitude,
		&created.Longitude,
		&created.Instagram,
		&created.Tiktok,
		&created.Facebook,
		&created.Website,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return nil, shared.NewInternalError("Gagal menyimpan data perusahaan ke tbl_company", err)
	}

	log.Printf("[company.repository.go] created company: %+v", created)

	return created, nil
}

func (r *postgresCompanyRepository) ExistByName(ctx context.Context, name string) (bool, error) {
	if r.db == nil {
		return false, shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM tbl_company
			WHERE LOWER(name) = LOWER($1)
		)
	`

	var exists bool
	if err := exec.QueryRowContext(ctx, query, name).Scan(&exists); err != nil {
		return false, shared.NewInternalError("Gagal memeriksa nama perusahaan di tbl_company", err)
	}

	return exists, nil
}
