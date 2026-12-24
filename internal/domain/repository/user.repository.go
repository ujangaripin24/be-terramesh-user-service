package repository

import (
	"context"
	"database/sql"
	"errors"

	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	messagebroker "be-terramesh-user-service/internal/shared/message-broker"

	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository interface {
	UpsertFromEvent(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id string) (*entity.User, error)
	UpdateUserDetail(ctx context.Context, id string, user *entity.User) error
	UpdateRoleUser(ctx context.Context, id string, user *entity.User) error
	GetAllUserDetail(ctx context.Context) ([]entity.User, error)
}

type postgresUserRepository struct {
	db *sql.DB
}

// GetAllUserDetail implements [UserRepository].
func (r *postgresUserRepository) GetAllUserDetail(ctx context.Context) ([]entity.User, error) {
	if r.db == nil {
		return nil, shared.ErrDatabaseUnavailable
	}

	const query = `SELECT id, email, role, username FROM tbl_users`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, shared.NewInternalError("Gagal mengambil data user dari tbl_users", err)
	}
	defer rows.Close()

	users := []entity.User{}
	for rows.Next() {
		var data entity.User
		if err := rows.Scan(&data.ID, &data.Email, &data.Role, &data.Username); err != nil {
			return nil, shared.NewInternalError("Gagal mengambil data user dari tbl_users", err)
		}
		users = append(users, data)
	}

	if err := rows.Err(); err != nil {
		return nil, shared.NewInternalError("Terjadi kesalahan saat membaca baris data user", err)
	}

	return users, nil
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

// UpdateUserDetail implements [UserRepository].
func (r *postgresUserRepository) UpdateUserDetail(ctx context.Context, id string, user *entity.User) error {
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

// UpdateRoleUser implements [UserRepository].
func (r *postgresUserRepository) UpdateRoleUser(ctx context.Context, id string, user *entity.User) error {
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
			AND LOWER(role) <> 'SUPERADMIN'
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
