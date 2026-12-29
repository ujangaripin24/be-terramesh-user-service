package entity

import "time"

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

type CreateCompany struct {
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

type UpdateCompany struct {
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

type GetAllCompaniesFilter struct {
	Search string
	Page   int
	Size   int
	Filter string
}

type PaginatedCompanies struct {
	Companies  []Company
	TotalItems int64
	Page       int
	Size       int
	TotalPages int
	Filter     string
	Search     string
}
