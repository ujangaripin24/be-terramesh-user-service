package delivery

import (
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared"
	"be-terramesh-user-service/internal/shared/interceptor"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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
		userGroup.GET("/get-all", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.GetAllUserDetail)
		userGroup.PUT("/update/profile", h.UpdateDetailUser)
		userGroup.PUT("/update/role/profile", h.UpdateRoleUser)
		userGroup.GET("/useronly", interceptor.RequireRoles(interceptor.RoleUser), h.UserOnly)
		userGroup.GET("/adminonly", interceptor.RequireRoles(interceptor.RoleAdmin), h.AdminOnly)
		userGroup.GET("/superadminonly", interceptor.RequireRoles(interceptor.RoleSuperAdmin), h.SuperadminOnly)
		userGroup.GET("/superandadmin", interceptor.RequireRoles(interceptor.RoleSuperAdmin, interceptor.RoleAdmin), h.AdminAndSuperadminOnly)
	}
	r.GET("/user/userbyuuid/:user_uuid", h.GetUserByUUID)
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

func (h *UserHandler) GetUserByUUID(c *gin.Context) {
	rawUUID := c.Param("user_uuid")

	user, err := h.userUsecase.GetUserByUUID(c.Request.Context(), rawUUID)
	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Data pengguna berdasarkan UUID berhasil diambil",
		ToGetUserByUUIDResponse(user),
	)
}

func (h *UserHandler) UpdateDetailUser(c *gin.Context) {
	userID := strings.TrimSpace(interceptor.GetUserIDFromContext(c))
	if userID == "" {
		shared.ErrorResponse(c, shared.ErrMissingAuthToken)
		return
	}

	log.Println("[user.handler] UpdateDetailUser: ", userID)

	var req entity.UpdateUserDetailRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Address = strings.TrimSpace(req.Address)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.LinkPict = strings.TrimSpace(req.LinkPict)
	req.LinkCoverPict = strings.TrimSpace(req.LinkCoverPict)
	req.UUIDCompany = strings.TrimSpace(req.UUIDCompany)

	if err := binding.Validator.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, shared.ParseBindError(err))
		return
	}

	updatedUser, err := h.userUsecase.UpdateUserDetail(c.Request.Context(), userID, req)
	log.Println("[user.handler] UpdateDetailUser: ", updatedUser)

	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Detail pengguna berhasil diperbarui dari user-service",
		nil,
	)
}

func (h *UserHandler) UpdateRoleUser(c *gin.Context) {
	userID := strings.TrimSpace(interceptor.GetUserIDFromContext(c))
	if userID == "" {
		shared.ErrorResponse(c, shared.ErrMissingAuthToken)
		return
	}

	log.Println("[user.handler] UpdateDetailUser: ", userID)

	var req entity.UpdateUserRoleRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		shared.ErrorResponse(c, err)
		return
	}
	if err := binding.Validator.ValidateStruct(&req); err != nil {
		shared.ErrorResponse(c, shared.ParseBindError(err))
		return
	}

	updatedUser, err := h.userUsecase.UpdateUserRole(c.Request.Context(), userID, req)
	log.Println("[user.handler] UpdateDetailUser: ", updatedUser)

	if err != nil {
		shared.ErrorResponse(c, err)
		return
	}

	shared.SuccessResponse(
		c,
		http.StatusOK,
		"[SERVICE-USER] Detail pengguna berhasil diperbarui dari user-service",
		nil,
	)
}

func (h *UserHandler) GetAllUserDetail(c *gin.Context) {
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
		search = strings.TrimSpace(c.Query("email"))
	}

	paginatedUsers, err := h.userUsecase.GetAllUserDetail(c.Request.Context(), entity.GetAllUsersFilter{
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
		"[SERVICE-USER] Daftar pengguna berhasil diambil dari user-service",
		ToGetAllUserDetailResponse(paginatedUsers),
	)
}

func decodeStrictJSON(c *gin.Context, dst any) *shared.AppError {
	if c.Request.Body == nil {
		return shared.NewBadRequestError(
			"EMPTY_REQUEST_BODY",
			"Request body JSON tidak boleh kosong",
			nil,
		)
	}

	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return shared.ParseBindError(err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return shared.NewBadRequestError(
			"INVALID_JSON_SYNTAX",
			"Request body hanya boleh berisi satu objek JSON yang valid",
			err,
		)
	}

	return nil
}
