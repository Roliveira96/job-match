package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/job-match/backend/internal/infra/messaging"
	"github.com/job-match/backend/internal/module/notification/service"
	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type NotificationWorker struct {
	db        *gorm.DB
	nats      *messaging.Client
	emailSvc  *service.EmailService
	logger    *zap.Logger
	cancelCtx context.Context
	cancel    context.CancelFunc
}

func NewNotificationWorker(
	db *gorm.DB,
	nats *messaging.Client,
	emailSvc *service.EmailService,
	logger *zap.Logger,
) *NotificationWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &NotificationWorker{
		db:        db,
		nats:      nats,
		emailSvc:  emailSvc,
		logger:    logger,
		cancelCtx: ctx,
		cancel:    cancel,
	}
}

func (w *NotificationWorker) Start() {
	if w.nats == nil || w.nats.JetStream == nil {
		w.logger.Warn("NATS JetStream client is nil, notification worker will not start")
		return
	}

	go func() {
		w.logger.Info("starting notification worker stream and consumer setup...")
		ctx := w.cancelCtx

		// 1. Ensure stream NOTIFICATIONS exists
		// "jobmatch.>" casa qualquer profundidade (ex: jobmatch.user.registered);
		// "jobmatch.*" casaria apenas um token e deixaria os eventos fora do stream.
		stream, err := w.nats.JetStream.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
			Name:     "NOTIFICATIONS",
			Subjects: []string{"jobmatch.>"},
		})
		if err != nil {
			w.logger.Error("failed to create or update stream", zap.Error(err))
			return
		}

		// 2. Ensure durable consumer notification-worker exists
		consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
			Durable:   "notification-worker",
			AckPolicy: jetstream.AckExplicitPolicy,
		})
		if err != nil {
			w.logger.Error("failed to create or update consumer", zap.Error(err))
			return
		}

		w.logger.Info("notification worker consumer started successfully, listening for events...")

		// 3. Start consuming
		iter, err := consumer.Messages()
		if err != nil {
			w.logger.Error("failed to get messages iterator", zap.Error(err))
			return
		}

		for {
			select {
			case <-ctx.Done():
				w.logger.Info("notification worker stopped")
				return
			default:
				msg, err := iter.Next()
				if err != nil {
					// Don't log error if context is canceled
					select {
					case <-ctx.Done():
						return
					default:
					}
					w.logger.Error("error getting next message, retrying in 2 seconds...", zap.Error(err))
					time.Sleep(2 * time.Second)
					continue
				}

				w.processMessage(msg)
			}
		}
	}()
}

func (w *NotificationWorker) Stop() {
	w.cancel()
}

func (w *NotificationWorker) processMessage(msg jetstream.Msg) {
	subject := msg.Subject()
	w.logger.Info("received notification event", zap.String("subject", subject))

	var err error
	switch subject {
	case "jobmatch.user.registered":
		err = w.handleUserRegistered(msg.Data())
	case "jobmatch.match.created":
		err = w.handleMatchCreated(msg.Data())
	default:
		w.logger.Warn("unknown subject received, skipping", zap.String("subject", subject))
		_ = msg.Ack()
		return
	}

	if err != nil {
		w.logger.Error("failed to process message, negative ack (will retry)", zap.Error(err))
		_ = msg.Nak()
		return
	}

	if err := msg.Ack(); err != nil {
		w.logger.Error("failed to ack message", zap.Error(err))
	}
}

type userRegisteredPayload struct {
	UserID            string `json:"user_id"`
	FirstName         string `json:"first_name"`
	Email             string `json:"email"`
	VerificationToken string `json:"verification_token"`
}

func (w *NotificationWorker) handleUserRegistered(data []byte) error {
	var payload userRegisteredPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		w.logger.Error("failed to unmarshal user registered payload", zap.Error(err))
		return nil // Non-retryable parsing error
	}

	w.logger.Info("processing welcome email", zap.String("email", payload.Email))
	return w.emailSvc.SendWelcomeEmail(payload.Email, payload.FirstName, payload.VerificationToken)
}

type matchCreatedPayload struct {
	MatchID   string `json:"match_id"`
	JobID     string `json:"job_id"`
	UserID    string `json:"user_id"`
	CompanyID string `json:"company_id"`
}

func (w *NotificationWorker) handleMatchCreated(data []byte) error {
	var payload matchCreatedPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		w.logger.Error("failed to unmarshal match created payload", zap.Error(err))
		return nil // Non-retryable parsing error
	}

	w.logger.Info("processing match email", zap.String("match_id", payload.MatchID))

	var candidate struct {
		FirstName string
		LastName  string
		Email     string
	}
	if err := w.db.Table("project-manager.users").Select("first_name, last_name, email").Where("id = ?", payload.UserID).Scan(&candidate).Error; err != nil {
		return fmt.Errorf("query candidate: %w", err)
	}

	var job struct {
		Title     string
		CompanyID string
	}
	if err := w.db.Table("project-manager.jobs").Select("title, company_id").Where("id = ?", payload.JobID).Scan(&job).Error; err != nil {
		return fmt.Errorf("query job: %w", err)
	}

	var company struct {
		Name        string
		OwnerUserID string
	}
	if err := w.db.Table("project-manager.companies").Select("name, owner_user_id").Where("id = ?", job.CompanyID).Scan(&company).Error; err != nil {
		return fmt.Errorf("query company: %w", err)
	}

	var recruiter struct {
		Email string
	}
	if err := w.db.Table("project-manager.users").Select("email").Where("id = ?", company.OwnerUserID).Scan(&recruiter).Error; err != nil {
		return fmt.Errorf("query recruiter email: %w", err)
	}

	candidateName := fmt.Sprintf("%s %s", candidate.FirstName, candidate.LastName)

	return w.emailSvc.SendMatchCreatedEmail(
		candidateName,
		candidate.Email,
		company.Name,
		recruiter.Email,
		job.Title,
	)
}
