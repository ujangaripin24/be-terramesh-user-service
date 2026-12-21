package entity

import "time"

const (
	EventUserActivated     = "USER_ACTIVATED"
	SupportedSchemaVersion = 1
)

type User struct {
	ID        string
	EventType string
	Username  string
	Email     string
	Role      string
	Provider  string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserActivatedEventData struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Provider  string    `json:"provider"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
