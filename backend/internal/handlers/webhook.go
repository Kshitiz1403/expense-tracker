package handlers

import (
	"errors"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"
	"expense-tracker/internal/services"
	"expense-tracker/internal/workers"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// maxWebhookBody caps the request size. SMS payloads are at most a few KB.
const maxWebhookBody = 64 << 10

type WebhookHandler struct {
	smsRepo    *repository.SMSRepository
	processor  *services.TransactionProcessor
	taskClient *workers.TaskClient
	webhookID  string
	verifier   *services.WebhookVerifier
}

func NewWebhookHandler(
	smsRepo *repository.SMSRepository,
	processor *services.TransactionProcessor,
	taskClient *workers.TaskClient,
	webhookID string,
	webhookSecret string,
) *WebhookHandler {
	return &WebhookHandler{
		smsRepo:    smsRepo,
		processor:  processor,
		taskClient: taskClient,
		webhookID:  webhookID,
		verifier:   services.NewWebhookVerifier(webhookSecret),
	}
}

// HandleSMSWebhook processes incoming SMS webhooks from Android SMS Gateway (v1).
func (h *WebhookHandler) HandleSMSWebhook(c *gin.Context) {
	h.handleSMS(c, &androidGatewayProvider{}, func(body []byte) error {
		return h.verifier.VerifyTimestamped(body, c.GetHeader("X-Signature"), c.GetHeader("X-Timestamp"))
	})
}

// HandleSMSWebhookV2 processes incoming SMS webhooks from the v2 provider.
func (h *WebhookHandler) HandleSMSWebhookV2(c *gin.Context) {
	h.handleSMS(c, &v2Provider{}, func(body []byte) error {
		return h.verifier.VerifyBody(body, c.GetHeader("X-Signature"))
	})
}

// handleSMS is the shared handler logic used by all provider-specific endpoints.
func (h *WebhookHandler) handleSMS(c *gin.Context, provider SMSWebhookProvider, verify func(body []byte) error) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Request body too large"})
			return
		}
		log.Printf("Error reading request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := verify(body); err != nil {
		log.Printf("Rejected SMS webhook from %s: %v", c.ClientIP(), err)
		if errors.Is(err, services.ErrWebhookSecretNotSet) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Webhooks are not configured"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	sms, err := provider.Parse(body)
	if err != nil {
		log.Printf("Error parsing webhook payload: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON payload"})
		return
	}

	// Idempotency check
	existing, err := h.smsRepo.GetByEventID(sms.EventID)
	if err != nil {
		log.Printf("Error checking for duplicate: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	if existing != nil {
		log.Printf("Duplicate webhook received: %s", sms.EventID)
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Webhook already processed",
			"id":      existing.ID,
		})
		return
	}

	msg := &models.SMSMessage{
		DeviceID:    sms.DeviceID,
		EventType:   sms.EventType,
		EventID:     sms.EventID,
		WebhookID:   sms.WebhookID,
		Message:     sms.Message,
		PhoneNumber: sms.PhoneNumber,
		SimNumber:   sms.SimNumber,
		MessageID:   sms.MessageID,
		ReceivedAt:  sms.ReceivedAt,
		RawPayload:  string(body),
		IPAddress:   c.ClientIP(),
		Processed:   false,
	}

	if err := h.smsRepo.Create(msg); err != nil {
		log.Printf("Error storing SMS message: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store message"})
		return
	}

	log.Printf("SMS webhook received and stored: ID=%s, EventID=%s, From=%s",
		msg.ID, msg.EventID, msg.PhoneNumber)

	if err := h.taskClient.EnqueueProcessSMS(c.Request.Context(), msg.ID); err != nil {
		log.Printf("Error enqueueing SMS processing task: %v", err)
		// Don't fail the webhook — task enqueue failure is non-fatal
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Webhook received successfully",
		"id":      msg.ID,
	})
}
