package delivery

type CreateCompanyRequest struct {
	Name                string  `json:"name" binding:"required,min=3,max=150"`
	Address             string  `json:"address" binding:"required,min=10,max=500"`
	LinkLocationCompany string  `json:"link_location_company" binding:"required,url"`
	Latitude            float64 `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude           float64 `json:"longitude" binding:"required,min=-180,max=180"`
	Instagram           string  `json:"instagram" binding:"url"`
	Tiktok              string  `json:"tiktok" binding:"url"`
	Facebook            string  `json:"facebook" binding:"url"`
	Website             string  `json:"website" binding:"url"`
}
