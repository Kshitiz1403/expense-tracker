package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func sign(secret, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

// The body is deliberately invalid JSON: a request that passes verification
// stops at 400 in the parser, before it needs a database.
func TestWebhookVerification(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret, body = "test-secret", "not json"
	at := func(d time.Duration) string { return strconv.FormatInt(time.Now().Add(d).Unix(), 10) }
	now, old, future := at(0), at(-10*time.Minute), at(10*time.Minute)

	tests := []struct {
		name, secret, path, body, signature, timestamp string
		want                                           int
	}{
		{"v1 valid", secret, "/v1", body, sign(secret, body+now), now, 400},
		{"v1 unsigned", secret, "/v1", body, "", "", 401},
		{"v1 wrong secret", secret, "/v1", body, sign("other", body+now), now, 401},
		{"v1 tampered body", secret, "/v1", body + "x", sign(secret, body+now), now, 401},
		{"v1 timestamp before body", secret, "/v1", body, sign(secret, now+body), now, 401},
		{"v1 swapped timestamp", secret, "/v1", body, sign(secret, body+old), now, 401},
		{"v1 replayed", secret, "/v1", body, sign(secret, body+old), old, 401},
		{"v1 future", secret, "/v1", body, sign(secret, body+future), future, 401},
		{"v1 missing timestamp", secret, "/v1", body, sign(secret, body), "", 401},
		{"v1 no secret configured", "", "/v1", body, sign("", body+now), now, 503},
		{"v1 oversized", secret, "/v1", strings.Repeat("x", maxWebhookBody+1), "", "", 413},
		{"v2 valid", secret, "/v2", body, sign(secret, body), "", 400},
		{"v2 unsigned", secret, "/v2", body, "", "", 401},
		{"v2 no secret configured", "", "/v2", body, sign("", body), "", 503},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewWebhookHandler(nil, nil, nil, "", tt.secret)
			r := gin.New()
			r.POST("/v1", h.HandleSMSWebhook)
			r.POST("/v2", h.HandleSMSWebhookV2)
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("X-Signature", tt.signature)
			req.Header.Set("X-Timestamp", tt.timestamp)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", w.Code, tt.want, w.Body)
			}
		})
	}
}
