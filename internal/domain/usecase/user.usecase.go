package usecase

import (
	"context"
	"fmt"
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
}

type userUsecase struct {
	userRepo repository.UserRepository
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
	user, err := u.userRepo.FindByID(ctx, userUUID)
	fmt.Println("ini user usecase: ", user)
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

	user, err := u.userRepo.FindByID(ctx, cleanID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, shared.ErrAccountInactive
	}

	updateDetailUser := &entity.User{
		ID:            cleanID,
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Address:       req.Address,
		PhoneNumber:   req.PhoneNumber,
		LinkPict:      req.LinkPict,
		LinkCoverPict: req.LinkCoverPict,
		UUIDCompany:   req.UUIDCompany,
	}

	updateUser := u.userRepo.UpdateUserDetail(ctx, cleanID, updateDetailUser)
	if updateUser != nil {
		return nil, updateUser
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
