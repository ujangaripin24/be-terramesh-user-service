package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/shared"
	"time"
)

type CreateCompanyRequest struct {
	Name                string  `json:"name" binding:"required,min=3,max=100"`
	Address             string  `json:"address" binding:"required,min=10,max=100"`
	LinkLocationCompany string  `json:"link_location_company" binding:"required,url,max=100"`
	Latitude            float64 `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude           float64 `json:"longitude" binding:"required,min=-180,max=180"`
	Instagram           string  `json:"instagram" binding:"omitempty,url,max=100"`
	Tiktok              string  `json:"tiktok" binding:"omitempty,url,max=100"`
	Facebook            string  `json:"facebook" binding:"omitempty,url,max=100"`
	Website             string  `json:"website" binding:"omitempty,url,max=100"`
}

type UpdateCompanyRequest struct {
	Name                string  `json:"name" binding:"required,min=3,max=100"`
	Address             string  `json:"address" binding:"required,min=10,max=100"`
	LinkLocationCompany string  `json:"link_location_company" binding:"required,url,max=100"`
	Latitude            float64 `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude           float64 `json:"longitude" binding:"required,min=-180,max=180"`
	Instagram           string  `json:"instagram" binding:"omitempty,url,max=100"`
	Tiktok              string  `json:"tiktok" binding:"omitempty,url,max=100"`
	Facebook            string  `json:"facebook" binding:"omitempty,url,max=100"`
	Website             string  `json:"website" binding:"omitempty,url,max=100"`
}

type CompanyResponse struct {
	ID                  string    `json:"id"`
	EventType           string    `json:"event_type"`
	Name                string    `json:"name"`
	Address             string    `json:"address"`
	LinkLocationCompany string    `json:"link_location_company"`
	Latitude            float64   `json:"latitude"`
	Longitude           float64   `json:"longitude"`
	Instagram           string    `json:"instagram"`
	Tiktok              string    `json:"tiktok"`
	Facebook            string    `json:"facebook"`
	Website             string    `json:"website"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func ToCompanyResponse(c *entity.Company) CompanyResponse {
	if c == nil {
		return CompanyResponse{}
	}
	return CompanyResponse{
		ID:                  c.ID,
		EventType:           c.EventType,
		Name:                c.Name,
		Address:             c.Address,
		LinkLocationCompany: c.LinkLocationCompany,
		Latitude:            c.Latitude,
		Longitude:           c.Longitude,
		Instagram:           c.Instagram,
		Tiktok:              c.Tiktok,
		Facebook:            c.Facebook,
		Website:             c.Website,
		CreatedAt:           c.CreatedAt,
		UpdatedAt:           c.UpdatedAt,
	}
}

func ToPaginatedCompaniesResponse(paginated *entity.PaginatedCompanies) shared.PaginatedResponse[CompanyResponse] {
	if paginated == nil {
		return shared.NewPaginatedResponse([]CompanyResponse{}, 0, shared.ListQuery{
			Page:   shared.DefaultPage,
			Size:   shared.DefaultSize,
			Filter: shared.SortFilterNews,
		})
	}

	items := make([]CompanyResponse, 0, len(paginated.Companies))
	for i := range paginated.Companies {
		items = append(items, ToCompanyResponse(&paginated.Companies[i]))
	}

	return shared.NewPaginatedResponse(items, paginated.TotalItems, paginated.Query)
}
