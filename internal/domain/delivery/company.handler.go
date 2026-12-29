package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared"
	"be-terramesh-user-service/internal/shared/interceptor"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type CompanyHandler struct {
	companyUsecase usecase.CompanyUsecase
	authMiddleware gin.HandlerFunc
}

func NewCompanyHandler(
	companyUsecase usecase.CompanyUsecase,
	authMiddleware gin.HandlerFunc,
) *CompanyHandler {
	return &CompanyHandler{
		companyUsecase: companyUsecase,
		authMiddleware: authMiddleware,
	}
}

func (h *CompanyHandler) RegisterRoutes(r *gin.Engine) {
	companyGroup := r.Group("/company", h.authMiddleware)
	{
		companyGroup.POST("/create", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.Create)
		companyGroup.GET("/get-all", h.GetAll)
		companyGroup.GET("/detail/:company_uuid", h.GetByID)
		companyGroup.PUT("/update/:company_uuid", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.Update)
		companyGroup.PATCH("/update/:company_uuid", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.Update)
		companyGroup.DELETE("/delete/:company_uuid", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.Delete)
	}
}

func (h *CompanyHandler) Create(c *gin.Context) {
	var req CreateCompanyRequest
	if err := shared.DecodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Address = strings.TrimSpace(req.Address)
	req.LinkLocationCompany = strings.TrimSpace(req.LinkLocationCompany)
	req.Instagram = strings.TrimSpace(req.Instagram)
	req.Tiktok = strings.TrimSpace(req.Tiktok)
	req.Facebook = strings.TrimSpace(req.Facebook)
	req.Website = strings.TrimSpace(req.Website)

	if err := shared.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	created, err := h.companyUsecase.Create(c.Request.Context(), &entity.CreateCompanyInput{
		Name:                req.Name,
		Address:             req.Address,
		LinkLocationCompany: req.LinkLocationCompany,
		Latitude:            req.Latitude,
		Longitude:           req.Longitude,
		Instagram:           req.Instagram,
		Tiktok:              req.Tiktok,
		Facebook:            req.Facebook,
		Website:             req.Website,
	})
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusCreated,
		"[SERVICE-USER] Berhasil membuat data company",
		ToCompanyResponse(created),
	)
}

func (h *CompanyHandler) GetAll(c *gin.Context) {
	listQuery, queryErr := shared.ParseListQuery(c, "name")
	if queryErr != nil {
		shared.ErrorResponse(c, queryErr)
		return
	}

	paginatedCompanies, err := h.companyUsecase.GetAll(c.Request.Context(), listQuery)
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Daftar company berhasil diambil dari user-service",
		ToPaginatedCompaniesResponse(paginatedCompanies),
	)
}

func (h *CompanyHandler) GetByID(c *gin.Context) {
	rawUUID := c.Param("company_uuid")

	company, err := h.companyUsecase.GetByID(c.Request.Context(), rawUUID)
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Data company berdasarkan UUID berhasil diambil",
		ToCompanyResponse(company),
	)
}

func (h *CompanyHandler) Update(c *gin.Context) {
	rawUUID := c.Param("company_uuid")

	var req UpdateCompanyRequest
	if err := shared.DecodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Address = strings.TrimSpace(req.Address)
	req.LinkLocationCompany = strings.TrimSpace(req.LinkLocationCompany)
	req.Instagram = strings.TrimSpace(req.Instagram)
	req.Tiktok = strings.TrimSpace(req.Tiktok)
	req.Facebook = strings.TrimSpace(req.Facebook)
	req.Website = strings.TrimSpace(req.Website)

	if err := shared.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	updated, err := h.companyUsecase.Update(c.Request.Context(), rawUUID, &entity.UpdateCompanyInput{
		Name:                req.Name,
		Address:             req.Address,
		LinkLocationCompany: req.LinkLocationCompany,
		Latitude:            req.Latitude,
		Longitude:           req.Longitude,
		Instagram:           req.Instagram,
		Tiktok:              req.Tiktok,
		Facebook:            req.Facebook,
		Website:             req.Website,
	})
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Data company berhasil diperbarui",
		ToCompanyResponse(updated),
	)
}

func (h *CompanyHandler) Delete(c *gin.Context) {
	rawUUID := c.Param("company_uuid")

	if err := h.companyUsecase.Delete(c.Request.Context(), rawUUID); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Data company berhasil dihapus",
		gin.H{
			"id": strings.TrimSpace(rawUUID),
		},
	)
}
