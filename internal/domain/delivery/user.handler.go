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

type UserHandler struct {
	userUsecase    usecase.UserUsecase
	authMiddleware gin.HandlerFunc
}

func NewUserHandler(userUsecase usecase.UserUsecase, authMiddleware gin.HandlerFunc) *UserHandler {
	return &UserHandler{
		userUsecase:    userUsecase,
		authMiddleware: authMiddleware,
	}
}

func (h *UserHandler) RegisterRoutes(r *gin.Engine) {
	userGroup := r.Group("/user", h.authMiddleware)
	{
		userGroup.GET("/profile", h.GetMyProfile)
		userGroup.GET("/get-all", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.GetAll)
		userGroup.GET("/detail/:user_uuid", h.GetByID)
		userGroup.PUT("/update/profile", h.UpdateDetail)
		userGroup.PATCH("/update/profile", h.UpdateDetail)
		userGroup.PUT("/update/role/profile", h.UpdateRole)
		userGroup.PATCH("/update/role/profile", h.UpdateRole)

		userGroup.GET("/useronly", interceptor.RequireRoles(interceptor.RoleUser), h.UserOnly)
		userGroup.GET("/adminonly", interceptor.RequireRoles(interceptor.RoleAdmin), h.AdminOnly)
		userGroup.GET("/superadminonly", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.SuperadminOnly)
		userGroup.GET("/superandadmin", interceptor.RequireRoles(interceptor.RoleSuperAdmin, interceptor.RoleAdmin), h.AdminAndSuperadminOnly)
	}

	// Backward-compatible route
	r.GET("/user/userbyuuid/:user_uuid", h.GetByID)
}

func (h *UserHandler) GetMyProfile(c *gin.Context) {
	userID := interceptor.GetUserIDFromContext(c)

	user, err := h.userUsecase.GetMyProfile(c.Request.Context(), userID)
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Data profil pengguna berhasil diambil dari user-service",
		ToUserProfileResponse(user),
	)
}

func (h *UserHandler) GetAll(c *gin.Context) {
	listQuery, queryErr := shared.ParseListQuery(c, "email")
	if queryErr != nil {
		shared.ErrorResponse(c, queryErr)
		return
	}

	paginatedUsers, err := h.userUsecase.GetAll(c.Request.Context(), listQuery)
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Daftar pengguna berhasil diambil dari user-service",
		ToPaginatedUsersResponse(paginatedUsers),
	)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	rawUUID := c.Param("user_uuid")

	user, err := h.userUsecase.GetByID(c.Request.Context(), rawUUID)
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Data pengguna berdasarkan UUID berhasil diambil",
		ToUserProfileResponse(user),
	)
}

func (h *UserHandler) UpdateDetail(c *gin.Context) {
	userID := strings.TrimSpace(interceptor.GetUserIDFromContext(c))
	if userID == "" {
		shared.ErrorResponse(c, shared.ErrMissingAuthToken)
		return
	}

	var req UpdateUserDetailRequest
	if err := shared.DecodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.CompanyName = strings.TrimSpace(req.CompanyName)
	req.Address = strings.TrimSpace(req.Address)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.LinkPict = strings.TrimSpace(req.LinkPict)
	req.LinkCoverPict = strings.TrimSpace(req.LinkCoverPict)
	req.UUIDCompany = strings.TrimSpace(req.UUIDCompany)

	if err := shared.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	updatedUser, err := h.userUsecase.UpdateDetail(c.Request.Context(), userID, &entity.UpdateUserDetailInput{
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		CompanyName:   req.CompanyName,
		Address:       req.Address,
		PhoneNumber:   req.PhoneNumber,
		LinkPict:      req.LinkPict,
		LinkCoverPict: req.LinkCoverPict,
		UUIDCompany:   req.UUIDCompany,
	})
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Detail pengguna berhasil diperbarui dari user-service",
		ToUserProfileResponse(updatedUser),
	)
}

func (h *UserHandler) UpdateRole(c *gin.Context) {
	userID := strings.TrimSpace(interceptor.GetUserIDFromContext(c))
	if userID == "" {
		shared.ErrorResponse(c, shared.ErrMissingAuthToken)
		return
	}

	var req UpdateUserRoleRequest
	if err := shared.DecodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	req.Role = entity.UserRole(strings.ToUpper(strings.TrimSpace(string(req.Role))))

	if err := shared.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	updatedUser, err := h.userUsecase.UpdateRole(c.Request.Context(), userID, &entity.UpdateUserRoleInput{
		Role: req.Role,
	})
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Role pengguna berhasil diperbarui dari user-service",
		ToUserProfileResponse(updatedUser),
	)
}

func (h *UserHandler) SuperadminOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Superadmin only",
		gin.H{
			"user_id": interceptor.GetUserIDFromContext(c),
			"role":    interceptor.GetUserRoleFromContext(c),
		},
	)
}

func (h *UserHandler) AdminOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Admin only",
		gin.H{
			"user_id": interceptor.GetUserIDFromContext(c),
			"role":    interceptor.GetUserRoleFromContext(c),
		},
	)
}

func (h *UserHandler) AdminAndSuperadminOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Admin and superadmin only",
		gin.H{
			"user_id": interceptor.GetUserIDFromContext(c),
			"role":    interceptor.GetUserRoleFromContext(c),
		},
	)
}

func (h *UserHandler) UserOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] User only",
		gin.H{
			"user_id": interceptor.GetUserIDFromContext(c),
			"role":    interceptor.GetUserRoleFromContext(c),
		},
	)
}
