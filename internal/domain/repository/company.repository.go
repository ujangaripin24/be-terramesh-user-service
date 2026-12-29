package repository

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type CompanyRepository interface {
	CompanyCreate(ctx context.Context, company *entity.Company) (*entity.Company, error)
	FindByID(ctx context.Context, id string) (*entity.Company, error)
	FindAll(ctx context.Context, filter entity.GetAllCompaniesFilter) (*entity.PaginatedCompanies, error)
	CompanyUpdate(ctx context.Context, id string, company *entity.Company) (*entity.Company, error)
	CompanyDelete(ctx context.Context, id string) error
	ExistByName(ctx context.Context, name string) (bool, error)
	ExistByNameExceptID(ctx context.Context, name, excludeID string) (bool, error)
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
	err := r.db.QueryRowContext(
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

	return created, nil
}

func (r *postgresCompanyRepository) FindByID(ctx context.Context, id string) (*entity.Company, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	const query = `
		SELECT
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
		FROM tbl_company
		WHERE id = $1
		LIMIT 1
	`

	company := &entity.Company{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&company.ID,
		&company.EventType,
		&company.Name,
		&company.Address,
		&company.LinkLocationCompany,
		&company.Latitude,
		&company.Longitude,
		&company.Instagram,
		&company.Tiktok,
		&company.Facebook,
		&company.Website,
		&company.CreatedAt,
		&company.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, shared.ErrCompanyNotFound
		}
		return nil, shared.NewInternalError("Gagal mengambil data perusahaan dari tbl_company", err)
	}

	return company, nil
}

func (r *postgresCompanyRepository) FindAll(ctx context.Context, filter entity.GetAllCompaniesFilter) (*entity.PaginatedCompanies, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	cleanSearch := strings.TrimSpace(filter.Search)
	likePattern := "%" + escapeLikePattern(cleanSearch) + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM tbl_company
		WHERE ($1 = '' OR name ILIKE $2 ESCAPE '\' OR address ILIKE $2 ESCAPE '\')
	`

	var totalItems int64
	if err := r.db.QueryRowContext(ctx, countQuery, cleanSearch, likePattern).Scan(&totalItems); err != nil {
		return nil, shared.NewInternalError("Gagal menghitung total data perusahaan di tbl_company", err)
	}

	sortDirection := "DESC"
	if strings.EqualFold(filter.Filter, entity.SortFilterOlds) {
		sortDirection = "ASC"
	}

	offset := (filter.Page - 1) * filter.Size
	dataQuery := fmt.Sprintf(`
		SELECT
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
		FROM tbl_company
		WHERE ($1 = '' OR name ILIKE $2 ESCAPE '\' OR address ILIKE $2 ESCAPE '\')
		ORDER BY updated_at %s, id ASC
		LIMIT $3 OFFSET $4
	`, sortDirection)

	rows, err := r.db.QueryContext(ctx, dataQuery, cleanSearch, likePattern, filter.Size, offset)
	if err != nil {
		return nil, shared.NewInternalError("Gagal mengambil daftar perusahaan dari tbl_company", err)
	}
	defer rows.Close()

	companies := make([]entity.Company, 0, filter.Size)
	for rows.Next() {
		var c entity.Company
		if err := rows.Scan(
			&c.ID,
			&c.EventType,
			&c.Name,
			&c.Address,
			&c.LinkLocationCompany,
			&c.Latitude,
			&c.Longitude,
			&c.Instagram,
			&c.Tiktok,
			&c.Facebook,
			&c.Website,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, shared.NewInternalError("Gagal membaca baris data perusahaan dari tbl_company", err)
		}
		companies = append(companies, c)
	}

	if err := rows.Err(); err != nil {
		return nil, shared.NewInternalError("Terjadi kesalahan saat iterasi data perusahaan", err)
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = int((totalItems + int64(filter.Size) - 1) / int64(filter.Size))
	}

	return &entity.PaginatedCompanies{
		Companies:  companies,
		TotalItems: totalItems,
		Page:       filter.Page,
		Size:       filter.Size,
		TotalPages: totalPages,
		Filter:     filter.Filter,
		Search:     cleanSearch,
	}, nil
}

func (r *postgresCompanyRepository) CompanyUpdate(ctx context.Context, id string, company *entity.Company) (*entity.Company, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	const query = `
		UPDATE tbl_company
		SET event_type            = $2,
		    name                  = $3,
		    address               = $4,
		    link_location_company = $5,
		    latitude              = $6,
		    longitude             = $7,
		    instagram             = $8,
		    tiktok                = $9,
		    facebook              = $10,
		    website               = $11,
		    updated_at            = CURRENT_TIMESTAMP
		WHERE id = $1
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

	updated := &entity.Company{}
	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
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
		&updated.ID,
		&updated.EventType,
		&updated.Name,
		&updated.Address,
		&updated.LinkLocationCompany,
		&updated.Latitude,
		&updated.Longitude,
		&updated.Instagram,
		&updated.Tiktok,
		&updated.Facebook,
		&updated.Website,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, shared.ErrCompanyNotFound
		}
		return nil, shared.NewInternalError("Gagal memperbarui data perusahaan di tbl_company", err)
	}

	return updated, nil
}

func (r *postgresCompanyRepository) CompanyDelete(ctx context.Context, id string) error {
	if r.db == nil {
		return shared.ErrDatabaseUnavailable
	}

	res, err := r.db.ExecContext(ctx, `DELETE FROM tbl_company WHERE id = $1`, id)
	if err != nil {
		return shared.NewInternalError("Gagal menghapus data perusahaan dari tbl_company", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return shared.NewInternalError("Gagal memeriksa status penghapusan perusahaan", err)
	}
	if rowsAffected == 0 {
		return shared.ErrCompanyNotFound
	}

	return nil
}

func (r *postgresCompanyRepository) ExistByName(ctx context.Context, name string) (bool, error) {
	if r.db == nil {
		return false, shared.ErrDatabaseUnavailable
	}

	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM tbl_company
			WHERE LOWER(name) = LOWER($1)
		)
	`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, name).Scan(&exists); err != nil {
		return false, shared.NewInternalError("Gagal memeriksa nama perusahaan di tbl_company", err)
	}

	return exists, nil
}

func (r *postgresCompanyRepository) ExistByNameExceptID(ctx context.Context, name, excludeID string) (bool, error) {
	if r.db == nil {
		return false, shared.ErrDatabaseUnavailable
	}

	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM tbl_company
			WHERE LOWER(name) = LOWER($1)
			  AND id <> $2
		)
	`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, name, excludeID).Scan(&exists); err != nil {
		return false, shared.NewInternalError("Gagal memeriksa duplikasi nama perusahaan di tbl_company", err)
	}

	return exists, nil
}
