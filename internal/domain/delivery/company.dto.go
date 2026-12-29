package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"time"
)

type CreateCompanyRequest struct {
	Name                string  `json:"name" binding:"required,min=3,max=100"`
	Address             string  `json:"address" binding:"required,min=10,max=500"`
	LinkLocationCompany string  `json:"link_location_company" binding:"required,url"`
	Latitude            float64 `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude           float64 `json:"longitude" binding:"required,min=-180,max=180"`
	Instagram           string  `json:"instagram" binding:"omitempty,url"`
	Tiktok              string  `json:"tiktok" binding:"omitempty,url"`
	Facebook            string  `json:"facebook" binding:"omitempty,url"`
	Website             string  `json:"website" binding:"omitempty,url"`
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
