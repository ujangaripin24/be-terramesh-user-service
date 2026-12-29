package entity

import (
	"be-terramesh-user-service/internal/shared"
	"time"
)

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

type UpdateUserDetailInput struct {
	FirstName     string
	LastName      string
	CompanyName   string
	Address       string
	PhoneNumber   string
	LinkPict      string
	LinkCoverPict string
	UUIDCompany   string
}

type UpdateUserRoleInput struct {
	Role UserRole
}

type PaginatedUsers struct {
	Users      []User
	TotalItems int64
	Query      shared.ListQuery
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

type UserDetailUpdatedEventData struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	Provider      string    `json:"provider"`
	IsActive      bool      `json:"is_active"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	CompanyName   string    `json:"company_name"`
	Address       string    `json:"address"`
	PhoneNumber   string    `json:"phone_number"`
	LinkPict      string    `json:"link_pict"`
	LinkCoverPict string    `json:"link_cover_pict"`
	UUIDCompany   string    `json:"uuid_company"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserRoleUpdatedEventData struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Provider  string    `json:"provider"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
