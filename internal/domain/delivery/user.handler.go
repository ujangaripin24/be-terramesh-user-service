package delivery

import (
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared"
	"be-terramesh-user-service/internal/shared/interceptor"
	"net/http"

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
		userGroup.GET("/useronly", interceptor.RequireRoles(interceptor.RoleUser), h.UserOnly)
		userGroup.GET("/adminonly", interceptor.RequireRoles(interceptor.RoleAdmin), h.AdminOnly)
		userGroup.GET("/superadminonly", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.SuperadminOnly)
		userGroup.GET("/superandadmin", interceptor.RequireRoles(interceptor.RoleSuperAdmin, interceptor.RoleAdmin), h.AdminAndSuperadminOnly)
	}
}

// GetMyProfile mengambil profil user dari tabel lokal tbl_users milik user-service
// berdasarkan UUID hasil terjemahan JWT access_token (tanpa memanggil auth-service).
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
