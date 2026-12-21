#!/bin/bash
# Sends a signed test SMS to the v1 webhook.
# Usage: SMS_GATEWAY_SECRET=... ./scripts/test_webhook.sh [base-url]
set -euo pipefail

: "${SMS_GATEWAY_SECRET:?Set SMS_GATEWAY_SECRET to the value the API uses}"
BASE_URL="${1:-http://localhost:8080}"
TIMESTAMP="$(date +%s)"

BODY='{
  "deviceId":"test-device",
  "event":"sms:received",
  "id":"TEST-WEBHOOK-001",
  "payload":{
    "message":"Your A/c XX6424 debited by Rs. 420.00 on 06/01/26; APNA DHABA TASTE OF credited. RRN 637200331357. Available balance Rs. 35,860.49. Team IDFC FIRST Bank",
    "receivedAt":"2026-01-06T22:00:09.000+05:30",
    "messageId":"1d937ed2",
    "phoneNumber":"JD-IDFCFB-S",
    "simNumber":1
  },
  "webhookId":"pixel9"
}'

# The signature covers the body followed by the timestamp.
SIGNATURE="$(printf '%s%s' "$BODY" "$TIMESTAMP" | openssl dgst -sha256 -hmac "$SMS_GATEWAY_SECRET" | sed 's/^.*= //')"

curl -X POST "$BASE_URL/api/webhooks/sms" \
  -H "Content-Type: application/json" \
  -H "X-Timestamp: $TIMESTAMP" \
  -H "X-Signature: $SIGNATURE" \
  --data-binary "$BODY"
echo ""
