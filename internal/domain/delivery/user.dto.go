package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	"time"
)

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
	Role entity.UserRole `json:"role" binding:"required,oneof=SUPERADMIN ADMIN USER GUEST"`
}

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
	CompanyName   string    `json:"company_name"`
	Address       string    `json:"address"`
	PhoneNumber   string    `json:"phone_number"`
	LinkPict      string    `json:"link_pict"`
	LinkCoverPict string    `json:"link_cover_pict"`
	UUIDCompany   string    `json:"uuid_company"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserSummaryResponse struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToUserProfileResponse(u *entity.User) UserProfileResponse {
	if u == nil {
		return UserProfileResponse{}
	}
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
		CompanyName:   u.CompanyName,
		Address:       u.Address,
		PhoneNumber:   u.PhoneNumber,
		LinkPict:      u.LinkPict,
		LinkCoverPict: u.LinkCoverPict,
		UUIDCompany:   u.UUIDCompany,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

func ToPaginatedUsersResponse(paginated *entity.PaginatedUsers) shared.PaginatedResponse[UserSummaryResponse] {
	if paginated == nil {
		return shared.NewPaginatedResponse([]UserSummaryResponse{}, 0, shared.ListQuery{
			Page:   shared.DefaultPage,
			Size:   shared.DefaultSize,
			Filter: shared.SortFilterNews,
		})
	}

	items := make([]UserSummaryResponse, 0, len(paginated.Users))
	for _, u := range paginated.Users {
		items = append(items, UserSummaryResponse{
			ID:        u.ID,
			Username:  u.Username,
			Email:     u.Email,
			Role:      u.Role,
			IsActive:  u.IsActive,
			UpdatedAt: u.UpdatedAt,
		})
	}

	return shared.NewPaginatedResponse(items, paginated.TotalItems, paginated.Query)
}
