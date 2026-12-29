package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared"
	"be-terramesh-user-service/internal/shared/interceptor"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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

func (h *CompanyHandler) CompanyRoutes(c *gin.Engine) {
	companyGroup := c.Group("/company", h.authMiddleware)
	{
		companyGroup.POST("/create", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.CreateCompanyData)
		companyGroup.GET("/get-all", h.GetAllCompanyData)
		companyGroup.GET("/detail/:company_uuid", h.GetCompanyByUUID)
		companyGroup.PUT("/update/:company_uuid", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.UpdateCompanyData)
		companyGroup.DELETE("/delete/:company_uuid", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.DeleteCompanyData)
	}
}

func (h *CompanyHandler) CreateCompanyData(c *gin.Context) {
	var req CreateCompanyRequest
	if err := decodeStrictJSON(c, &req); err != nil {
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

	if err := binding.Validator.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, shared.ParseBindError(err))
		return
	}

	companyCreated, err := h.companyUsecase.CompanyCreate(c.Request.Context(), &entity.CreateCompany{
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
		ToCompanyResponse(companyCreated),
	)
}

func (h *CompanyHandler) GetAllCompanyData(c *gin.Context) {
	var fieldErrors []shared.ValidationFieldError

	page := usecase.DefaultPaginationPage
	if rawPage := strings.TrimSpace(c.Query("page")); rawPage != "" {
		parsedPage, err := strconv.Atoi(rawPage)
		if err != nil || parsedPage < 1 {
			fieldErrors = append(fieldErrors, shared.ValidationFieldError{
				Field:   "page",
				Message: "page harus berupa angka bulat minimal 1",
			})
		} else {
			page = parsedPage
		}
	}

	size := usecase.DefaultPaginationSize
	if rawSize := strings.TrimSpace(c.Query("size")); rawSize != "" {
		parsedSize, err := strconv.Atoi(rawSize)
		if err != nil || parsedSize < 1 || parsedSize > usecase.MaxPaginationSize {
			fieldErrors = append(fieldErrors, shared.ValidationFieldError{
				Field:   "size",
				Message: fmt.Sprintf("size harus berupa angka bulat antara 1 sampai %d", usecase.MaxPaginationSize),
			})
		} else {
			size = parsedSize
		}
	}

	filter := strings.ToLower(strings.TrimSpace(c.DefaultQuery("filter", entity.SortFilterNews)))
	if filter != entity.SortFilterNews && filter != entity.SortFilterOlds {
		fieldErrors = append(fieldErrors, shared.ValidationFieldError{
			Field:   "filter",
			Message: "filter harus bernilai 'news' (terbaru) atau 'olds' (terlama)",
		})
	}

	if len(fieldErrors) > 0 {
		shared.ErrorResponse(c, shared.NewValidationError(fieldErrors))
		return
	}

	search := strings.TrimSpace(c.Query("search"))
	if search == "" {
		search = strings.TrimSpace(c.Query("name"))
	}

	paginatedCompanies, err := h.companyUsecase.CompanyGetAll(c.Request.Context(), entity.GetAllCompaniesFilter{
		Search: search,
		Page:   page,
		Size:   size,
		Filter: filter,
	})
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

func (h *CompanyHandler) GetCompanyByUUID(c *gin.Context) {
	rawUUID := c.Param("company_uuid")

	company, err := h.companyUsecase.CompanyGetByID(c.Request.Context(), rawUUID)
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

func (h *CompanyHandler) UpdateCompanyData(c *gin.Context) {
	rawUUID := c.Param("company_uuid")

	var req UpdateCompanyRequest
	if err := decodeStrictJSON(c, &req); err != nil {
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

	if err := binding.Validator.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, shared.ParseBindError(err))
		return
	}

	companyUpdated, err := h.companyUsecase.CompanyUpdate(c.Request.Context(), rawUUID, &entity.UpdateCompany{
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
		ToCompanyResponse(companyUpdated),
	)
}

func (h *CompanyHandler) DeleteCompanyData(c *gin.Context) {
	rawUUID := c.Param("company_uuid")

	if err := h.companyUsecase.CompanyDelete(c.Request.Context(), rawUUID); err != nil {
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
