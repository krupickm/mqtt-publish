package plugin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/krupickm/mqttpublish-datasource/pkg/mqtt"
)

const (
	errCodeTopicNotAllowed   = "topic_not_allowed"
	errCodePayloadTooLarge   = "payload_too_large"
	errCodeBrokerUnavailable = "broker_unavailable"
	errCodeBrokerTimeout     = "broker_timeout"

	maxRequestIDLen = 64
)

// receipt is the 202 body.
type receipt struct {
	RequestID   string `json:"requestId"`
	Topic       string `json:"topic"`
	QoS         byte   `json:"qos"`
	Retain      bool   `json:"retain"`
	Bytes       int    `json:"bytes"`
	PublishedAt string `json:"publishedAt"`
}

type errorBody struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

// resolveRequestID echoes a caller-supplied id of up to 64 characters and
// otherwise generates one.
func resolveRequestID(reqID string) string {
	if reqID != "" && len(reqID) <= maxRequestIDLen {
		return reqID
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func jsonResponse(status int, reqID string, body any) *backend.CallResourceResponse {
	b, _ := json.Marshal(body) // plain structs of basic types cannot fail
	return &backend.CallResourceResponse{
		Status: status,
		Headers: map[string][]string{
			"Content-Type": {"application/json"},
			"X-Request-Id": {reqID},
		},
		Body: b,
	}
}

func errorResponse(status int, code, message, reqID string) *backend.CallResourceResponse {
	return jsonResponse(status, reqID, errorBody{Error: code, Message: message, RequestID: reqID})
}

// audit is the seam for the full audit log (WP4.1); for now one log line.
func audit(user *backend.User, reqID, topic string, size int, result string) {
	login, role := "", ""
	if user != nil {
		login, role = user.Login, user.Role
	}
	log.DefaultLogger.Info("publish", "requestId", reqID, "user", login, "role", role,
		"topic", topic, "bytes", size, "result", result)
}

// runPublish is the publish pipeline: validate, authorize, filter, size,
// publish, audit, respond. It is independent of HTTP routing.
func (d *Datasource) runPublish(_ context.Context, user *backend.User, settings PublishSettings,
	topicLevels []string, payload []byte, reqID string) *backend.CallResourceResponse {
	reqID = resolveRequestID(reqID)

	fail := func(topic string, status int, code, msg string) *backend.CallResourceResponse {
		audit(user, reqID, topic, len(payload), code)
		return errorResponse(status, code, msg, reqID)
	}

	topic, err := parseTopicPath(topicLevels)
	if err != nil {
		return fail("", http.StatusBadRequest, errCodeInvalidTopic, "Neplatné téma MQTT zprávy.")
	}
	if err := authorize(user, settings); err != nil {
		return fail(topic, http.StatusForbidden, errCodeForbidden, "Nemáte oprávnění k publikování.")
	}
	if !matchFilters(topic, settings.TopicFilters) {
		return fail(topic, http.StatusForbidden, errCodeTopicNotAllowed, "Toto téma není povoleno.")
	}
	if len(payload) > settings.MaxPayloadBytes {
		return fail(topic, http.StatusRequestEntityTooLarge, errCodePayloadTooLarge, "Zpráva je příliš velká.")
	}

	timeout := time.Duration(settings.PublishTimeoutMs) * time.Millisecond
	err = d.Client.Publish(topic, payload, settings.QoS, settings.Retain, timeout)
	switch {
	case err == nil:
	case errors.Is(err, mqtt.ErrTimeout):
		return fail(topic, http.StatusGatewayTimeout, errCodeBrokerTimeout,
			"Vypršel časový limit při publikování na broker.")
	default: // ErrNotConnected and broker-side failures alike
		return fail(topic, http.StatusBadGateway, errCodeBrokerUnavailable, "MQTT broker není dostupný.")
	}

	audit(user, reqID, topic, len(payload), "ok")
	return jsonResponse(http.StatusAccepted, reqID, receipt{
		RequestID:   reqID,
		Topic:       topic,
		QoS:         settings.QoS,
		Retain:      settings.Retain,
		Bytes:       len(payload),
		PublishedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
}
