package plugin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/krupickm/mqttpublish-datasource/pkg/mqtt"
)

const (
	errCodeTopicNotAllowed   = "topic_not_allowed"
	errCodePayloadTooLarge   = "payload_too_large"
	errCodeBrokerUnavailable = "broker_unavailable"
	errCodeBrokerTimeout     = "broker_timeout"
	errCodeInvalidOption     = "invalid_option"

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

// runPublish is the publish pipeline: validate, authorize, filter, size,
// publish, audit, respond. It is independent of HTTP routing.
func (d *Datasource) runPublish(_ context.Context, user *backend.User, settings PublishSettings,
	topicLevels []string, rawQuery string, payload []byte, reqID string) *backend.CallResourceResponse {
	reqID = resolveRequestID(reqID)

	login, role := "", ""
	if user != nil {
		login, role = user.Login, user.Role
	}
	qos, retain := settings.QoS, settings.Retain // instance defaults; query may override
	record := func(topic, result string, latency time.Duration) {
		audit(auditRecord{
			reqID: reqID, login: login, role: role, dsUID: d.UID, topic: topic,
			qos: qos, retain: retain, size: len(payload), payload: payload, logPayload: settings.LogPayload,
			result: result, latency: latency,
		})
	}
	failAfter := func(latency time.Duration, topic string, status int, code, msg string) *backend.CallResourceResponse {
		record(topic, code, latency)
		return errorResponse(status, code, msg, reqID)
	}
	fail := func(topic string, status int, code, msg string) *backend.CallResourceResponse {
		return failAfter(0, topic, status, code, msg)
	}

	topic, err := parseTopicPath(topicLevels)
	if err != nil {
		return fail("", http.StatusBadRequest, errCodeInvalidTopic, "Invalid MQTT topic.")
	}
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return fail(topic, http.StatusBadRequest, errCodeInvalidOption, "Malformed query string.")
	}
	if v, ok := query["qos"]; ok {
		if len(v) != 1 || (v[0] != "0" && v[0] != "1" && v[0] != "2") {
			return fail(topic, http.StatusBadRequest, errCodeInvalidOption, "qos must be 0, 1 or 2.")
		}
		qos = v[0][0] - '0'
	}
	if v, ok := query["retain"]; ok {
		if len(v) != 1 || (v[0] != "true" && v[0] != "false") {
			return fail(topic, http.StatusBadRequest, errCodeInvalidOption, "retain must be true or false.")
		}
		retain = v[0] == "true"
	}
	if err := authorize(user, settings); err != nil {
		return fail(topic, http.StatusForbidden, errCodeForbidden, "You are not allowed to publish.")
	}
	if !matchFilters(topic, settings.TopicFilters) {
		return fail(topic, http.StatusForbidden, errCodeTopicNotAllowed, "This topic is not allowed.")
	}
	if len(payload) > settings.MaxPayloadBytes {
		return fail(topic, http.StatusRequestEntityTooLarge, errCodePayloadTooLarge, "Message payload is too large.")
	}

	timeout := time.Duration(settings.PublishTimeoutMs) * time.Millisecond
	start := time.Now()
	err = d.Client.Publish(topic, payload, qos, retain, timeout)
	latency := time.Since(start)
	switch {
	case err == nil:
	case errors.Is(err, mqtt.ErrTimeout):
		return failAfter(latency, topic, http.StatusGatewayTimeout, errCodeBrokerTimeout,
			"Timed out publishing to the broker.")
	default: // ErrNotConnected and broker-side failures alike
		return failAfter(latency, topic, http.StatusBadGateway, errCodeBrokerUnavailable, "MQTT broker is unavailable.")
	}

	record(topic, "ok", latency)
	return jsonResponse(http.StatusAccepted, reqID, receipt{
		RequestID:   reqID,
		Topic:       topic,
		QoS:         qos,
		Retain:      retain,
		Bytes:       len(payload),
		PublishedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
}
