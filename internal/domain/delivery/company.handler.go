package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared"
	"be-terramesh-user-service/internal/shared/interceptor"
	"log"
	"net/http"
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
	companyGroup := c.Group("/company")
	{
		companyGroup.POST("/create", h.authMiddleware, interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.CreateCompanyData)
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

	var fieldErrors []shared.ValidationFieldError
	if err := binding.Validator.ValidateStruct(&req); err != nil {
		bindErr := shared.ParseBindError(err)
		if len(bindErr.Details) > 0 {
			fieldErrors = append(fieldErrors, bindErr.Details...)
		} else {
			shared.ErrorResponse(c, bindErr)
			return
		}
	}
	if len(fieldErrors) > 0 {
		shared.ErrorResponse(c, shared.NewValidationError(fieldErrors))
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

	log.Println("[company.handler.go] create: ", companyCreated)

	shared.SuccessResponse(
		c,
		http.StatusCreated,
		"[SERVICE-USER] Berhasil membuat data company",
		ToCompanyResponse(companyCreated),
	)
}
