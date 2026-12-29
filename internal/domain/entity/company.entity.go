package entity

import (
	"be-terramesh-user-service/internal/shared"
	"time"
)

const (
	EventTypeCompanyCreate = "COMPANY_CREATE"
	EventTypeCompanyUpdate = "COMPANY_UPDATE"
	EventTypeCompanyDelete = "COMPANY_DELETE"
)

type Company struct {
	ID                  string
	EventType           string
	Name                string
	Address             string
	LinkLocationCompany string
	Latitude            float64
	Longitude           float64
	Instagram           string
	Tiktok              string
	Facebook            string
	Website             string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type CreateCompanyInput struct {
	Name                string
	Address             string
	LinkLocationCompany string
	Latitude            float64
	Longitude           float64
	Instagram           string
	Tiktok              string
	Facebook            string
	Website             string
}

type UpdateCompanyInput struct {
	Name                string
	Address             string
	LinkLocationCompany string
	Latitude            float64
	Longitude           float64
	Instagram           string
	Tiktok              string
	Facebook            string
	Website             string
}

type PaginatedCompanies struct {
	Companies  []Company
	TotalItems int64
	Query      shared.ListQuery
}
