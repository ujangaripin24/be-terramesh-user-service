package repository

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	messagebroker "be-terramesh-user-service/internal/shared/message-broker"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository interface {
	UpsertFromEvent(ctx context.Context, user *entity.User) error
	FindAll(ctx context.Context, query shared.ListQuery) (*entity.PaginatedUsers, error)
	FindByID(ctx context.Context, id string) (*entity.User, error)
	UpdateDetail(ctx context.Context, id string, user *entity.User) error
	UpdateRole(ctx context.Context, id string, user *entity.User) error
}

type postgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) UpsertFromEvent(ctx context.Context, user *entity.User) error {
	if r.db == nil {
		return shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	const query = `
		INSERT INTO tbl_users (
			id,
			event_type,
			username,
			email,
			role,
			provider,
			is_active,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE
		SET event_type = EXCLUDED.event_type,
		    username   = EXCLUDED.username,
		    email      = EXCLUDED.email,
		    role       = EXCLUDED.role,
		    provider   = EXCLUDED.provider,
		    is_active  = EXCLUDED.is_active,
		    updated_at = EXCLUDED.updated_at
		WHERE tbl_users.updated_at <= EXCLUDED.updated_at
	`

	_, err := exec.ExecContext(
		ctx,
		query,
		user.ID,
		user.EventType,
		user.Username,
		user.Email,
		user.Role,
		user.Provider,
		user.IsActive,
		user.CreatedAt.UTC(),
		user.UpdatedAt.UTC(),
	)
	if err != nil {
		return shared.NewInternalError("Gagal menyimpan sinkronisasi data user ke tbl_users", err)
	}

	return nil
}

func (r *postgresUserRepository) FindAll(ctx context.Context, query shared.ListQuery) (*entity.PaginatedUsers, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	likePattern := query.LikePattern()

	const countQuery = `
		SELECT COUNT(*)
		FROM tbl_users
		WHERE ($1 = '' OR email ILIKE $2 ESCAPE '\')
	`

	var totalItems int64
	if err := exec.QueryRowContext(ctx, countQuery, query.Search, likePattern).Scan(&totalItems); err != nil {
		return nil, shared.NewInternalError("Gagal menghitung total data user dari tbl_users", err)
	}

	dataQuery := fmt.Sprintf(`
		SELECT id, email, role, username, is_active, updated_at
		FROM tbl_users
		WHERE ($1 = '' OR email ILIKE $2 ESCAPE '\')
		ORDER BY updated_at %s, id ASC
		LIMIT $3 OFFSET $4
	`, query.SortDirection())

	rows, err := exec.QueryContext(ctx, dataQuery, query.Search, likePattern, query.Size, query.Offset())
	if err != nil {
		return nil, shared.NewInternalError("Gagal mengambil daftar user dari tbl_users", err)
	}
	defer rows.Close()

	users := make([]entity.User, 0, query.Size)
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.Role,
			&u.Username,
			&u.IsActive,
			&u.UpdatedAt,
		); err != nil {
			return nil, shared.NewInternalError("Gagal membaca baris data user dari tbl_users", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, shared.NewInternalError("Terjadi kesalahan saat iterasi baris data user", err)
	}

	return &entity.PaginatedUsers{
		Users:      users,
		TotalItems: totalItems,
		Query:      query,
	}, nil
}

func (r *postgresUserRepository) FindByID(ctx context.Context, id string) (*entity.User, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	const query = `
		SELECT
			id,
			event_type,
			username,
			email,
			role,
			provider,
			is_active,
			COALESCE(first_name, ''),
			COALESCE(last_name, ''),
			COALESCE(company_name, ''),
			COALESCE(address, ''),
			COALESCE(phone_number, ''),
			COALESCE(link_pict, ''),
			COALESCE(link_cover_pict, ''),
			COALESCE(uuid_company::text, ''),
			created_at,
			updated_at
		FROM tbl_users
		WHERE id = $1
		LIMIT 1
	`

	user := &entity.User{}
	err := exec.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.EventType,
		&user.Username,
		&user.Email,
		&user.Role,
		&user.Provider,
		&user.IsActive,
		&user.FirstName,
		&user.LastName,
		&user.CompanyName,
		&user.Address,
		&user.PhoneNumber,
		&user.LinkPict,
		&user.LinkCoverPict,
		&user.UUIDCompany,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, shared.ErrUserNotFound
		}
		return nil, shared.NewInternalError("Gagal mengambil data user dari tbl_users", err)
	}

	return user, nil
}

func (r *postgresUserRepository) UpdateDetail(ctx context.Context, id string, user *entity.User) error {
	if r.db == nil {
		return shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	const query = `
		UPDATE tbl_users
		SET event_type      = $2,
		    first_name      = $3,
		    last_name       = $4,
		    company_name    = $5,
		    address         = $6,
		    phone_number    = $7,
		    link_pict       = $8,
		    link_cover_pict = $9,
		    uuid_company    = NULLIF($10, '')::uuid,
		    updated_at      = NOW()
		WHERE id = $1
		RETURNING
			id,
			event_type,
			username,
			email,
			role,
			provider,
			is_active,
			COALESCE(first_name, ''),
			COALESCE(last_name, ''),
			COALESCE(company_name, ''),
			COALESCE(address, ''),
			COALESCE(phone_number, ''),
			COALESCE(link_pict, ''),
			COALESCE(link_cover_pict, ''),
			COALESCE(uuid_company::text, ''),
			created_at,
			updated_at
	`

	err := exec.QueryRowContext(
		ctx,
		query,
		id,
		entity.EventUserDetailUpdated,
		user.FirstName,
		user.LastName,
		user.CompanyName,
		user.Address,
		user.PhoneNumber,
		user.LinkPict,
		user.LinkCoverPict,
		user.UUIDCompany,
	).Scan(
		&user.ID,
		&user.EventType,
		&user.Username,
		&user.Email,
		&user.Role,
		&user.Provider,
		&user.IsActive,
		&user.FirstName,
		&user.LastName,
		&user.CompanyName,
		&user.Address,
		&user.PhoneNumber,
		&user.LinkPict,
		&user.LinkCoverPict,
		&user.UUIDCompany,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return shared.ErrUserNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return shared.ErrCompanyNotFound
		}
		return shared.NewInternalError("Gagal memperbarui data detail user", err)
	}

	return nil
}

func (r *postgresUserRepository) UpdateRole(ctx context.Context, id string, user *entity.User) error {
	if r.db == nil {
		return shared.ErrDatabaseUnavailable
	}

	exec := messagebroker.ExtractDBTX(ctx, r.db)
	const query = `
		UPDATE tbl_users
		SET event_type = $2,
		    role       = $3,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING
			id,
			event_type,
			username,
			email,
			role,
			provider,
			is_active,
			COALESCE(first_name, ''),
			COALESCE(last_name, ''),
			COALESCE(company_name, ''),
			COALESCE(address, ''),
			COALESCE(phone_number, ''),
			COALESCE(link_pict, ''),
			COALESCE(link_cover_pict, ''),
			COALESCE(uuid_company::text, ''),
			created_at,
			updated_at
	`

	err := exec.QueryRowContext(
		ctx,
		query,
		id,
		entity.EventUserUpdateRole,
		user.Role,
	).Scan(
		&user.ID,
		&user.EventType,
		&user.Username,
		&user.Email,
		&user.Role,
		&user.Provider,
		&user.IsActive,
		&user.FirstName,
		&user.LastName,
		&user.CompanyName,
		&user.Address,
		&user.PhoneNumber,
		&user.LinkPict,
		&user.LinkCoverPict,
		&user.UUIDCompany,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return shared.ErrUserNotFound
		}
		return shared.NewInternalError("Gagal memperbarui role user", err)
	}

	return nil
}
