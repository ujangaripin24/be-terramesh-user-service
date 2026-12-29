package usecase

import (
	"be-terramesh-user-service/internal/config"
	"be-terramesh-user-service/internal/domain/entity"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/shared"
	messagebroker "be-terramesh-user-service/internal/shared/message-broker"
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

type UserUsecase interface {
	GetAll(ctx context.Context, query shared.ListQuery) (*entity.PaginatedUsers, error)
	GetByID(ctx context.Context, userUUID string) (*entity.User, error)
	GetMyProfile(ctx context.Context, userUUID string) (*entity.User, error)
	UpdateDetail(ctx context.Context, userUUID string, input *entity.UpdateUserDetailInput) (*entity.User, error)
	UpdateRole(ctx context.Context, userUUID string, input *entity.UpdateUserRoleInput) (*entity.User, error)
	SyncActivatedUser(ctx context.Context, eventType string, data entity.UserActivatedEventData) error
	RegisterEventHandlers(consumer *messagebroker.EventConsumer)
}

type userUsecase struct {
	userRepo        repository.UserRepository
	broker          messagebroker.MessageBroker
	userEventsTopic string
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
		role = string(entity.RoleUser)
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

func (u *userUsecase) GetAll(ctx context.Context, query shared.ListQuery) (*entity.PaginatedUsers, error) {
	normalizedQuery, valErr := query.Normalize()
	if valErr != nil {
		return nil, valErr
	}

	return u.userRepo.FindAll(ctx, normalizedQuery)
}

func (u *userUsecase) GetByID(ctx context.Context, userUUID string) (*entity.User, error) {
	cleanID := strings.TrimSpace(userUUID)
	if !shared.IsValidUUID(cleanID) {
		return nil, shared.ErrInvalidUserUUID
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

func (u *userUsecase) UpdateDetail(ctx context.Context, userUUID string, input *entity.UpdateUserDetailInput) (*entity.User, error) {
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

	updatedUser := &entity.User{
		ID:            cleanID,
		FirstName:     strings.TrimSpace(input.FirstName),
		LastName:      strings.TrimSpace(input.LastName),
		CompanyName:   strings.TrimSpace(input.CompanyName),
		Address:       strings.TrimSpace(input.Address),
		PhoneNumber:   strings.TrimSpace(input.PhoneNumber),
		LinkPict:      strings.TrimSpace(input.LinkPict),
		LinkCoverPict: strings.TrimSpace(input.LinkCoverPict),
		UUIDCompany:   strings.TrimSpace(input.UUIDCompany),
	}

	if u.broker != nil {
		err = u.broker.WithinTransaction(ctx, func(txCtx context.Context) error {
			if txErr := u.userRepo.UpdateDetail(txCtx, cleanID, updatedUser); txErr != nil {
				return txErr
			}

			return u.broker.Publish(txCtx, messagebroker.PublishInput{
				Topic:         u.userEventsTopic,
				AggregateID:   updatedUser.ID,
				EventType:     entity.EventUserDetailUpdated,
				SchemaVersion: entity.SupportedSchemaVersion,
				Data: entity.UserDetailUpdatedEventData{
					ID:            updatedUser.ID,
					Username:      updatedUser.Username,
					Email:         updatedUser.Email,
					Role:          updatedUser.Role,
					Provider:      updatedUser.Provider,
					IsActive:      updatedUser.IsActive,
					FirstName:     updatedUser.FirstName,
					LastName:      updatedUser.LastName,
					CompanyName:   updatedUser.CompanyName,
					Address:       updatedUser.Address,
					PhoneNumber:   updatedUser.PhoneNumber,
					LinkPict:      updatedUser.LinkPict,
					LinkCoverPict: updatedUser.LinkCoverPict,
					UUIDCompany:   updatedUser.UUIDCompany,
					CreatedAt:     updatedUser.CreatedAt.UTC(),
					UpdatedAt:     updatedUser.UpdatedAt.UTC(),
				},
			})
		})
	} else {
		err = u.userRepo.UpdateDetail(ctx, cleanID, updatedUser)
	}
	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}

func (u *userUsecase) UpdateRole(ctx context.Context, userUUID string, input *entity.UpdateUserRoleInput) (*entity.User, error) {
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

	updatedUser := &entity.User{
		ID:        cleanID,
		Role:      strings.ToUpper(strings.TrimSpace(string(input.Role))),
		UpdatedAt: time.Now().UTC(),
	}

	if u.broker != nil {
		err = u.broker.WithinTransaction(ctx, func(txCtx context.Context) error {
			if txErr := u.userRepo.UpdateRole(txCtx, cleanID, updatedUser); txErr != nil {
				return txErr
			}

			return u.broker.Publish(txCtx, messagebroker.PublishInput{
				Topic:         u.userEventsTopic,
				AggregateID:   updatedUser.ID,
				EventType:     entity.EventUserUpdateRole,
				SchemaVersion: entity.SupportedSchemaVersion,
				Data: entity.UserRoleUpdatedEventData{
					ID:        updatedUser.ID,
					Username:  updatedUser.Username,
					Email:     updatedUser.Email,
					Role:      updatedUser.Role,
					Provider:  updatedUser.Provider,
					IsActive:  updatedUser.IsActive,
					CreatedAt: updatedUser.CreatedAt.UTC(),
					UpdatedAt: updatedUser.UpdatedAt.UTC(),
				},
			})
		})
	} else {
		err = u.userRepo.UpdateRole(ctx, cleanID, updatedUser)
	}
	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}
