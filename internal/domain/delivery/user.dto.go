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
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginationMeta struct {
	Page        int    `json:"page"`
	Size        int    `json:"size"`
	TotalItems  int64  `json:"total_items"`
	TotalPages  int    `json:"total_pages"`
	HasNext     bool   `json:"has_next"`
	HasPrevious bool   `json:"has_previous"`
	Filter      string `json:"filter"`
	Search      string `json:"search,omitempty"`
}

type PaginatedUsersResponse struct {
	Items      []UserSummaryResponse `json:"items"`
	Pagination PaginationMeta        `json:"pagination"`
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

func ToGetAllUserDetailResponse(paginated *entity.PaginatedUsers) PaginatedUsersResponse {
	if paginated == nil {
		return PaginatedUsersResponse{
			Items: []UserSummaryResponse{},
		}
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

	return PaginatedUsersResponse{
		Items: items,
		Pagination: PaginationMeta{
			Page:        paginated.Page,
			Size:        paginated.Size,
			TotalItems:  paginated.TotalItems,
			TotalPages:  paginated.TotalPages,
			HasNext:     paginated.TotalPages > 0 && paginated.Page < paginated.TotalPages,
			HasPrevious: paginated.Page > 1,
			Filter:      paginated.Filter,
			Search:      paginated.Search,
		},
	}
}

func ToGetUserByUUIDResponse(u *entity.User) UserProfileResponse {
	return ToUserProfileResponse(u)
}
