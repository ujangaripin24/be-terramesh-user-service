package entity

import "time"

type UserRole string

const (
	EventUserActivated     = "USER_ACTIVATED"
	EventUserDetailUpdated = "USER_DETAIL_UPDATED"
	EventUserUpdateRole    = "USER_ROLE_UPDATED"
	SupportedSchemaVersion = 1
)

const (
	RoleSuperAdmin UserRole = "SUPERADMIN"
	RoleAdmin      UserRole = "ADMIN"
	RoleUser       UserRole = "USER"
	RoleGuest      UserRole = "GUEST"
)

const (
	SortFilterNews = "news"
	SortFilterOlds = "olds"
)

type User struct {
	ID            string
	EventType     string
	Username      string
	Email         string
	Role          string
	Provider      string
	IsActive      bool
	FirstName     string
	LastName      string
	CompanyName   string
	Address       string
	PhoneNumber   string
	LinkPict      string
	LinkCoverPict string
	UUIDCompany   string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type UserActivatedEventData struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	Provider      string    `json:"provider"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	CompanyName   string    `json:"company_name"`
	Address       string    `json:"address"`
	PhoneNumber   string    `json:"phone_number"`
	LinkPict      string    `json:"link_pict"`
	LinkCoverPict string    `json:"link_cover_pict"`
	UUIDCompany   string    `json:"uuid_company"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// UserDetailUpdatedEventData adalah payload event ketika profil detail user diperbarui di user-service.
type UserDetailUpdatedEventData struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	CompanyName   string    `json:"company_name"`
	Address       string    `json:"address"`
	PhoneNumber   string    `json:"phone_number"`
	LinkPict      string    `json:"link_pict"`
	LinkCoverPict string    `json:"link_cover_pict"`
	UUIDCompany   string    `json:"uuid_company"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// UserRoleUpdatedEventData adalah payload event ketika role user diperbarui di user-service untuk disinkronkan ke service lain (misal auth-service).
type UserRoleUpdatedEventData struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateUserDetailRequest struct {
	FirstName     string `json:"first_name" binding:"required,max=100"`
	LastName      string `json:"last_name" binding:"required,max=100"`
	CompanyName   string `json:"company_name" binding:"omitempty,max=100"`
	Address       string `json:"address" binding:"omitempty"`
	PhoneNumber   string `json:"phone_number" binding:"omitempty,max=100"`
	LinkPict      string `json:"link_pict" binding:"omitempty,max=100"`
	LinkCoverPict string `json:"link_cover_pict" binding:"omitempty,max=100"`
	UUIDCompany   string `json:"uuid_company" binding:"omitempty,uuid"`
}

type UpdateUserRoleRequest struct {
	Role      UserRole  `json:"role" binding:"required,oneof=SUPERADMIN ADMIN USER GUEST"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetAllUsersFilter struct {
	Search string
	Page   int
	Size   int
	Filter string
}

type PaginatedUsers struct {
	Users      []User
	TotalItems int64
	Page       int
	Size       int
	TotalPages int
	Filter     string
	Search     string
}
