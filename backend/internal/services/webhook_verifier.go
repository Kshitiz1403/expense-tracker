package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// maxWebhookClockSkew is how far a signed timestamp may be from the server's
// clock, in either direction, before the request is treated as a replay.
const maxWebhookClockSkew = 5 * time.Minute

// ErrWebhookSecretNotSet is returned when no secret is configured. Webhooks
// are refused in that case rather than accepted unverified.
var ErrWebhookSecretNotSet = errors.New("webhook secret is not configured")

// WebhookVerifier checks the hex HMAC-SHA256 signatures sent by SMS apps.
type WebhookVerifier struct {
	secret string
	now    func() time.Time
}

func NewWebhookVerifier(secret string) *WebhookVerifier {
	return &WebhookVerifier{secret: secret, now: time.Now}
}

// VerifyTimestamped verifies a signature over body + timestamp (unix seconds),
// as sent by SMS Gateway for Android. The app re-signs each retry, so delayed
// deliveries still carry a fresh timestamp.
func (v *WebhookVerifier) VerifyTimestamped(body []byte, signature, timestamp string) error {
	if err := v.verify(signature, body, []byte(timestamp)); err != nil {
		return err
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}
	if skew := v.now().Sub(time.Unix(ts, 0)); skew > maxWebhookClockSkew || skew < -maxWebhookClockSkew {
		return fmt.Errorf("timestamp outside allowed window: off by %s", skew)
	}
	return nil
}

// VerifyBody verifies a signature over the body alone, as sent by SMS Forwarder.
func (v *WebhookVerifier) VerifyBody(body []byte, signature string) error {
	return v.verify(signature, body)
}

func (v *WebhookVerifier) verify(signature string, parts ...[]byte) error {
	if v.secret == "" {
		return ErrWebhookSecretNotSet
	}
	got, err := hex.DecodeString(signature)
	if err != nil {
		return errors.New("malformed signature")
	}
	mac := hmac.New(sha256.New, []byte(v.secret))
	for _, p := range parts {
		mac.Write(p)
	}
	if !hmac.Equal(got, mac.Sum(nil)) {
		return errors.New("invalid signature")
	}
	return nil
}
