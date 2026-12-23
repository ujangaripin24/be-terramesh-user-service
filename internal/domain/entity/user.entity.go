package entity

import "time"

const (
	EventUserActivated     = "USER_ACTIVATED"
	EventUserDetailUpdated = "USER_DETAIL_UPDATED"
	SupportedSchemaVersion = 1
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
	Address       string    `json:"address"`
	PhoneNumber   string    `json:"phone_number"`
	LinkPict      string    `json:"link_pict"`
	LinkCoverPict string    `json:"link_cover_pict"`
	UUIDCompany   string    `json:"uuid_company"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserDetailUpdate struct {
	ID            string `json:"id"`
	EventType     string `json:"event_type"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Address       string `json:"address"`
	PhoneNumber   string `json:"phone_number"`
	LinkPict      string `json:"link_pict"`
	LinkCoverPict string `json:"link_cover_pict"`
	UUIDCompany   string `json:"uuid_company"`
}

type UpdateUserDetailRequest struct {
	FirstName     string `json:"first_name" validate:"required"`
	LastName      string `json:"last_name" validate:"required"`
	Address       string `json:"address" validate:"omitempty"`
	PhoneNumber   string `json:"phone_number" validate:"omitempty"`
	LinkPict      string `json:"link_pict" validate:"omitempty"`
	LinkCoverPict string `json:"link_cover_pict" validate:"omitempty"`
	UUIDCompany   string `json:"uuid_company" validate:"omitempty"`
}
