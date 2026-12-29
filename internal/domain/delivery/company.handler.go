package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type CompanyHandler struct {
	companyUsecase usecase.CompanyUsecase
}

func NewCompanyHandler(
	companyUsecase usecase.CompanyUsecase,
) *CompanyHandler {
	return &CompanyHandler{
		companyUsecase: companyUsecase,
	}
}

func (h *CompanyHandler) CreateCompany(c *gin.Engine) {
	companyGroup := c.Group("/company")
	{
		companyGroup.POST("/create")
	}
}

func (h *CompanyHandler) CreateCompanyData(c *gin.Context) {
	var req CreateCompanyRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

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
	_, err := h.companyUsecase.CompanyCreate(c.Request.Context(), &entity.CreateCompany{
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
		"Berhasil membuat data company",
		nil,
	)
}
