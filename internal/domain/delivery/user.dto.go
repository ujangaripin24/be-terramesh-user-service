package delivery

import (
	"time"

	"be-terramesh-user-service/internal/domain/entity"
)

type UserProfileResponse struct {
	ID            string    `json:"id"`
	EventType     string    `json:"event_type"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	Provider      string    `json:"provider"`
	IsActive      bool      `json:"is_active"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Address       string    `json:"address"`
	PhoneNumber   string    `json:"phone_number"`
	LinkPict      string    `json:"link_pict"`
	LinkCoverPict string    `json:"link_cover_pict"`
	UUIDCompany   string    `json:"uuid_company"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserSummaryResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func ToUserProfileResponse(u *entity.User) UserProfileResponse {
	return UserProfileResponse{
		ID:            u.ID,
		EventType:     u.EventType,
		Username:      u.Username,
		Email:         u.Email,
		Role:          u.Role,
		Provider:      u.Provider,
		IsActive:      u.IsActive,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Address:       u.Address,
		PhoneNumber:   u.PhoneNumber,
		LinkPict:      u.LinkPict,
		LinkCoverPict: u.LinkCoverPict,
		UUIDCompany:   u.UUIDCompany,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

func ToGetAllUserDetailResponse(users []entity.User) []UserSummaryResponse {
	result := make([]UserSummaryResponse, 0, len(users))
	for _, u := range users {
		result = append(result, UserSummaryResponse{
			ID:       u.ID,
			Username: u.Username,
			Email:    u.Email,
			Role:     u.Role,
		})
	}
	return result
}

func ToGetUserByUUIDResponse(u *entity.User) UserProfileResponse {
	return ToUserProfileResponse(u)
}
