package delivery

import (
	"be-terramesh-user-service/internal/shared"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
}

func (h *UserHandler) SuperadminOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-AUTH] Superadmin only",
		nil,
	)
}

func (h *UserHandler) AdminOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-AUTH] Admin only",
		nil,
	)
}

func (h *UserHandler) AdminAndSuperadminOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-AUTH] Admin and superadmin only",
		nil,
	)
}

func (h *UserHandler) UserOnly(c *gin.Context) {
	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-AUTH] User only",
		nil,
	)
}
