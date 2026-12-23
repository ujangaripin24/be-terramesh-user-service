package delivery

import (
	"time"

	"be-terramesh-user-service/internal/domain/entity"
)

type UserProfileResponse struct {
	ID        string    `json:"id"`
	EventType string    `json:"event_type"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Provider  string    `json:"provider"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToUserProfileResponse(u *entity.User) UserProfileResponse {
	return UserProfileResponse{
		ID:        u.ID,
		EventType: u.EventType,
		Username:  u.Username,
		Email:     u.Email,
		Role:      u.Role,
		Provider:  u.Provider,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func ToGetUserByUUIDResponse(u *entity.User) UserProfileResponse {
	return UserProfileResponse{
		ID:        u.ID,
		EventType: u.EventType,
		Username:  u.Username,
		Email:     u.Email,
		Role:      u.Role,
		Provider:  u.Provider,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
