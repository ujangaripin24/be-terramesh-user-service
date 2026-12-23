package usecase

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
)

type UserUsecase interface {
	SyncActivatedUser(ctx context.Context, eventType string, data entity.UserActivatedEventData) error
	GetMyProfile(ctx context.Context, userUUID string) (*entity.User, error)
	GetUserByUUID(ctx context.Context, userUUID string) (*entity.User, error)
	UpdateUserDetail(ctx context.Context, userUUID string, req entity.UpdateUserDetailRequest) (*entity.User, error)
	UpdateUserRole(ctx context.Context, userUUID string, req entity.UpdateUserRoleRequest) (*entity.User, error)
}

type userUsecase struct {
	userRepo repository.UserRepository
}

// UpdateUserRole implements [UserUsecase].
func (u *userUsecase) UpdateUserRole(ctx context.Context, userUUID string, req entity.UpdateUserRoleRequest) (*entity.User, error) {
	cleanID := strings.TrimSpace(userUUID)
	if cleanID == "" {
		return nil, shared.ErrMissingAuthToken
	}

	log.Println("[user.usecase] UpdateUserRole: ", cleanID)

	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidAccessToken
	}

	user, err := u.userRepo.FindByID(ctx, cleanID)
	if err != nil {
		return nil, err
	}

	log.Println("[user.usecase] UpdateUserRole: ", user)

	if !user.IsActive {
		return nil, shared.ErrAccountInactive
	}

	updateRoleUser := &entity.User{
		ID:        cleanID,
		Role:      strings.ToUpper(string(req.Role)),
		UpdatedAt: time.Now().UTC(),
	}

	log.Println("[user.usecase] UpdateUserRole: ", updateRoleUser)

	if err := u.userRepo.UpdateRoleUser(ctx, cleanID, updateRoleUser); err != nil {
		return nil, err
	}

	return updateRoleUser, nil
}

func (u *userUsecase) SyncActivatedUser(ctx context.Context, eventType string, data entity.UserActivatedEventData) error {
	id := strings.TrimSpace(data.ID)
	username := strings.TrimSpace(data.Username)
	email := strings.ToLower(strings.TrimSpace(data.Email))
	role := strings.ToUpper(strings.TrimSpace(data.Role))
	provider := strings.ToUpper(strings.TrimSpace(data.Provider))

	if id == "" || username == "" || email == "" {
		return fmt.Errorf("payload event tidak lengkap (id=%q, username=%q, email=%q)", id, username, email)
	}
	if role == "" {
		role = "USER"
	}
	if provider == "" {
		provider = "MANUAL"
	}
	if eventType == "" {
		eventType = entity.EventUserActivated
	}

	createdAt := data.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := data.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}

	user := &entity.User{
		ID:        id,
		EventType: eventType,
		Username:  username,
		Email:     email,
		Role:      role,
		Provider:  provider,
		IsActive:  data.IsActive,
		CreatedAt: createdAt.UTC(),
		UpdatedAt: updatedAt.UTC(),
	}

	return u.userRepo.UpsertFromEvent(ctx, user)
}

func (u *userUsecase) GetMyProfile(ctx context.Context, userUUID string) (*entity.User, error) {
	cleanID := strings.TrimSpace(userUUID)
	if cleanID == "" {
		return nil, shared.ErrMissingAuthToken
	}
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidAccessToken
	}

	user, err := u.userRepo.FindByID(ctx, cleanID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, shared.ErrAccountInactive
	}

	return user, nil
}

// GetUserByUUID implements [UserUsecase].
func (u *userUsecase) GetUserByUUID(ctx context.Context, userUUID string) (*entity.User, error) {
	cleanID := strings.TrimSpace(userUUID)
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidUserUUID
	}

	user, err := u.userRepo.FindByID(ctx, cleanID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, shared.ErrUserNotFound
	}

	if !user.IsActive {
		return nil, shared.ErrAccountInactive
	}

	return user, nil
}

// UpdateUserDetail implements [UserUsecase].
func (u *userUsecase) UpdateUserDetail(ctx context.Context, userUUID string, req entity.UpdateUserDetailRequest) (*entity.User, error) {
	cleanID := strings.TrimSpace(userUUID)
	if cleanID == "" {
		return nil, shared.ErrMissingAuthToken
	}

	log.Println("[user.usecase] UpdateUserDetail: ", cleanID)

	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidAccessToken
	}

	user, err := u.userRepo.FindByID(ctx, cleanID)
	if err != nil {
		return nil, err
	}

	log.Println("[user.usecase] UpdateUserDetail: ", user)

	if !user.IsActive {
		return nil, shared.ErrAccountInactive
	}

	updateDetailUser := &entity.User{
		ID:            cleanID,
		FirstName:     strings.TrimSpace(req.FirstName),
		LastName:      strings.TrimSpace(req.LastName),
		Address:       strings.TrimSpace(req.Address),
		PhoneNumber:   strings.TrimSpace(req.PhoneNumber),
		LinkPict:      strings.TrimSpace(req.LinkPict),
		LinkCoverPict: strings.TrimSpace(req.LinkCoverPict),
		UUIDCompany:   strings.TrimSpace(req.UUIDCompany),
	}

	log.Println("[user.usecase] UpdateUserDetail: ", updateDetailUser)

	if err := u.userRepo.UpdateUserDetail(ctx, cleanID, updateDetailUser); err != nil {
		return nil, err
	}

	return updateDetailUser, nil
}

func NewUserUsecase(
	userRepo repository.UserRepository,
) UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
	}
}
