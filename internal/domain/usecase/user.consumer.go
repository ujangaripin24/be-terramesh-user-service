package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"be-terramesh-user-service/internal/config"
	"be-terramesh-user-service/internal/database"
	"be-terramesh-user-service/internal/domain/entity"

	"github.com/segmentio/kafka-go"
)

type UserEventConsumer struct {
	kafkaClient   *database.KafkaClient
	userUsecase   UserUsecase
	topic         string
	consumerGroup string
}

func NewUserEventConsumer(
	kafkaClient *database.KafkaClient,
	userUsecase UserUsecase,
	kafkaCfg *config.KafkaConfig,
) *UserEventConsumer {
	topic := config.DefaultAuthEventsTopic
	group := config.DefaultUserConsumerGroup
	if kafkaCfg != nil {
		if kafkaCfg.AuthEventsTopic != "" {
			topic = kafkaCfg.AuthEventsTopic
		}
		if kafkaCfg.ConsumerGroup != "" {
			group = kafkaCfg.ConsumerGroup
		}
	}

	return &UserEventConsumer{
		kafkaClient:   kafkaClient,
		userUsecase:   userUsecase,
		topic:         topic,
		consumerGroup: group,
	}
}

func (c *UserEventConsumer) Start(ctx context.Context) {
	if c == nil || c.kafkaClient == nil || c.userUsecase == nil {
		return
	}

	opts := database.ConsumerOptions{
		Topic:          c.topic,
		GroupID:        c.consumerGroup,
		MaxRetries:     3,
		InitialBackoff: 200 * time.Millisecond,
		ProcessTimeout: 10 * time.Second,
	}

	if err := c.kafkaClient.ConsumeWithDLT(ctx, opts, c.handleMessage); err != nil {
		log.Printf("[USER-CONSUMER] Consumer berhenti karena error: %v", err)
	}
}

func (c *UserEventConsumer) handleMessage(ctx context.Context, msg kafka.Message) error {
	var env database.EventEnvelope
	if err := json.Unmarshal(msg.Value, &env); err != nil {
		return fmt.Errorf("format JSON EventEnvelope tidak valid: %w", err)
	}

	if env.SchemaVersion != entity.SupportedSchemaVersion {
		return fmt.Errorf("versi skema event tidak didukung: got=%d want=%d",
			env.SchemaVersion, entity.SupportedSchemaVersion)
	}

	switch env.EventType {
	case entity.EventUserActivated:
		var data entity.UserActivatedEventData
		if err := json.Unmarshal(env.Data, &data); err != nil {
			return fmt.Errorf("gagal membaca data USER_ACTIVATED: %w", err)
		}

		if err := c.userUsecase.SyncActivatedUser(ctx, env.EventType, data); err != nil {
			return err
		}

		log.Printf("[USER-CONSUMER] User tersinkronisasi ke tbl_users (id=%s, username=%s, role=%s)",
			data.ID, data.Username, data.Role)
		return nil

	default:
		// Forward-compatible: abaikan jenis event baru yang tidak dikonsumsi oleh user-service
		log.Printf("[USER-CONSUMER] Mengabaikan event_type=%s (event_id=%s)", env.EventType, env.EventID)
		return nil
	}
}
