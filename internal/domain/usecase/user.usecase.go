package usecase

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"be-terramesh-user-service/internal/config"
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
	messagebroker "be-terramesh-user-service/internal/shared/message-broker"
)

const (
	DefaultPaginationPage = 1
	DefaultPaginationSize = 10
	MaxPaginationSize     = 100
)

type UserUsecase interface {
	SyncActivatedUser(ctx context.Context, eventType string, data entity.UserActivatedEventData) error
	GetMyProfile(ctx context.Context, userUUID string) (*entity.User, error)
	GetAllUserDetail(ctx context.Context, filter entity.GetAllUsersFilter) (*entity.PaginatedUsers, error)
	GetUserByUUID(ctx context.Context, userUUID string) (*entity.User, error)
	UpdateUserDetail(ctx context.Context, userUUID string, req entity.UpdateUserDetailRequest) (*entity.User, error)
	UpdateUserRole(ctx context.Context, userUUID string, req entity.UpdateUserRoleRequest) (*entity.User, error)
	RegisterEventHandlers(consumer *messagebroker.EventConsumer)
}

type userUsecase struct {
	userRepo        repository.UserRepository
	broker          messagebroker.MessageBroker
	userEventsTopic string
}

// GetAllUserDetail implements [UserUsecase].
func (u *userUsecase) GetAllUserDetail(ctx context.Context, filter entity.GetAllUsersFilter) (*entity.PaginatedUsers, error) {
	if filter.Page <= 0 {
		filter.Page = DefaultPaginationPage
	}
	if filter.Size <= 0 {
		filter.Size = DefaultPaginationSize
	}
	if filter.Size > MaxPaginationSize {
		return nil, shared.NewValidationError([]shared.ValidationFieldError{
			{
				Field:   "size",
				Message: fmt.Sprintf("size maksimal %d data per halaman", MaxPaginationSize),
			},
		})
	}

	cleanFilter := strings.ToLower(strings.TrimSpace(filter.Filter))
	if cleanFilter == "" {
		cleanFilter = entity.SortFilterNews
	}
	if cleanFilter != entity.SortFilterNews && cleanFilter != entity.SortFilterOlds {
		return nil, shared.NewValidationError([]shared.ValidationFieldError{
			{
				Field:   "filter",
				Message: "filter harus bernilai 'news' (terbaru) atau 'olds' (terlama)",
			},
		})
	}

	filter.Filter = cleanFilter
	filter.Search = strings.TrimSpace(filter.Search)

	return u.userRepo.GetAllUserDetail(ctx, filter)
}

func (u *userUsecase) RegisterEventHandlers(consumer *messagebroker.EventConsumer) {
	if consumer == nil {
		return
	}

	consumer.On(entity.EventUserActivated, func(ctx context.Context, evt messagebroker.EventEnvelope) error {
		var data entity.UserActivatedEventData
		if err := evt.DecodeData(&data); err != nil {
			return err
		}

		if err := u.SyncActivatedUser(ctx, evt.EventType, data); err != nil {
			return err
		}

		log.Printf("[USER-CONSUMER] User tersinkronisasi ke tbl_users (id=%s, username=%s, role=%s)",
			data.ID, data.Username, data.Role)
		return nil
	})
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

	updateDetailUser := &entity.User{
		ID:            cleanID,
		FirstName:     strings.TrimSpace(req.FirstName),
		LastName:      strings.TrimSpace(req.LastName),
		CompanyName:   strings.TrimSpace(req.CompanyName),
		Address:       strings.TrimSpace(req.Address),
		PhoneNumber:   strings.TrimSpace(req.PhoneNumber),
		LinkPict:      strings.TrimSpace(req.LinkPict),
		LinkCoverPict: strings.TrimSpace(req.LinkCoverPict),
		UUIDCompany:   strings.TrimSpace(req.UUIDCompany),
	}

	if u.broker != nil {
		err = u.broker.WithinTransaction(ctx, func(txCtx context.Context) error {
			if txErr := u.userRepo.UpdateUserDetail(txCtx, cleanID, updateDetailUser); txErr != nil {
				return txErr
			}

			return u.broker.Publish(txCtx, messagebroker.PublishInput{
				Topic:         u.userEventsTopic,
				AggregateID:   updateDetailUser.ID,
				EventType:     entity.EventUserDetailUpdated,
				SchemaVersion: entity.SupportedSchemaVersion,
				Data: entity.UserDetailUpdatedEventData{
					ID:            updateDetailUser.ID,
					Username:      updateDetailUser.Username,
					Email:         updateDetailUser.Email,
					Role:          updateDetailUser.Role,
					Provider:      updateDetailUser.Provider,
					IsActive:      updateDetailUser.IsActive,
					FirstName:     updateDetailUser.FirstName,
					LastName:      updateDetailUser.LastName,
					CompanyName:   updateDetailUser.CompanyName,
					Address:       updateDetailUser.Address,
					PhoneNumber:   updateDetailUser.PhoneNumber,
					LinkPict:      updateDetailUser.LinkPict,
					LinkCoverPict: updateDetailUser.LinkCoverPict,
					UUIDCompany:   updateDetailUser.UUIDCompany,
					CreatedAt:     updateDetailUser.CreatedAt.UTC(),
					UpdatedAt:     updateDetailUser.UpdatedAt.UTC(),
				},
			})
		})
	} else {
		err = u.userRepo.UpdateUserDetail(ctx, cleanID, updateDetailUser)
	}
	if err != nil {
		return nil, err
	}

	return updateDetailUser, nil
}

// UpdateUserRole implements [UserUsecase].
func (u *userUsecase) UpdateUserRole(ctx context.Context, userUUID string, req entity.UpdateUserRoleRequest) (*entity.User, error) {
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

	updateRoleUser := &entity.User{
		ID:        cleanID,
		Role:      strings.ToUpper(strings.TrimSpace(string(req.Role))),
		UpdatedAt: time.Now().UTC(),
	}

	if u.broker != nil {
		err = u.broker.WithinTransaction(ctx, func(txCtx context.Context) error {
			if txErr := u.userRepo.UpdateRoleUser(txCtx, cleanID, updateRoleUser); txErr != nil {
				return txErr
			}

			return u.broker.Publish(txCtx, messagebroker.PublishInput{
				Topic:         u.userEventsTopic,
				AggregateID:   updateRoleUser.ID,
				EventType:     entity.EventUserUpdateRole,
				SchemaVersion: entity.SupportedSchemaVersion,
				Data: entity.UserRoleUpdatedEventData{
					ID:        updateRoleUser.ID,
					Username:  updateRoleUser.Username,
					Email:     updateRoleUser.Email,
					Role:      updateRoleUser.Role,
					Provider:  updateRoleUser.Provider,
					IsActive:  updateRoleUser.IsActive,
					CreatedAt: updateRoleUser.CreatedAt.UTC(),
					UpdatedAt: updateRoleUser.UpdatedAt.UTC(),
				},
			})
		})
	} else {
		err = u.userRepo.UpdateRoleUser(ctx, cleanID, updateRoleUser)
	}
	if err != nil {
		return nil, err
	}

	return updateRoleUser, nil
}

func NewUserUsecase(
	userRepo repository.UserRepository,
	broker messagebroker.MessageBroker,
	kafkaCfg *config.KafkaConfig,
) UserUsecase {
	userEventsTopic := config.DefaultUserEventsTopic
	if kafkaCfg != nil && strings.TrimSpace(kafkaCfg.UserEventsTopic) != "" {
		userEventsTopic = strings.TrimSpace(kafkaCfg.UserEventsTopic)
	}

	return &userUsecase{
		userRepo:        userRepo,
		broker:          broker,
		userEventsTopic: userEventsTopic,
	}
}
