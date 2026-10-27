package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/krupickm/mqttpublish-datasource/pkg/mqtt"
)

type recordingClient struct {
	err     error
	calls   int
	topic   string
	payload []byte
	qos     byte
	retain  bool
	timeout time.Duration
}

func (f *recordingClient) IsConnected() bool { return true }
func (f *recordingClient) Dispose()          {}
func (f *recordingClient) Publish(topic string, payload []byte, qos byte, retain bool, timeout time.Duration) error {
	f.calls++
	f.topic, f.payload, f.qos, f.retain, f.timeout = topic, payload, qos, retain, timeout
	return f.err
}

func testSettings() PublishSettings {
	return PublishSettings{
		QoS: 1, Retain: true, TopicFilters: []string{"reactor1/#"},
		MinRole: RoleEditor, MaxPayloadBytes: 8, PublishTimeoutMs: 1500,
	}
}

func run(t *testing.T, fc *recordingClient, role string, levels []string, payload []byte, reqID string) (*backend.CallResourceResponse, map[string]any) {
	t.Helper()
	d := &Datasource{Client: fc}
	resp := d.runPublish(context.Background(), &backend.User{Login: "bob", Role: role},
		testSettings(), levels, payload, reqID)
	var body map[string]any
	if err := json.Unmarshal(resp.Body, &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if got := resp.Headers["Content-Type"]; len(got) != 1 || got[0] != "application/json" {
		t.Errorf("Content-Type = %v", got)
	}
	return resp, body
}

func assertError(t *testing.T, resp *backend.CallResourceResponse, body map[string]any, status int, code string) {
	t.Helper()
	if resp.Status != status {
		t.Errorf("status = %d, want %d", resp.Status, status)
	}
	if body["error"] != code {
		t.Errorf("error = %v, want %s", body["error"], code)
	}
	if m, _ := body["message"].(string); m == "" {
		t.Error("empty message")
	}
	id, _ := body["requestId"].(string)
	if id == "" || resp.Headers["X-Request-Id"][0] != id {
		t.Errorf("requestId %q vs header %v", id, resp.Headers["X-Request-Id"])
	}
}

func TestRunPublish_InvalidTopic(t *testing.T) {
	fc := &recordingClient{}
	resp, body := run(t, fc, "Editor", []string{"reactor1", "+"}, nil, "")
	assertError(t, resp, body, 400, "invalid_topic")
	if fc.calls != 0 {
		t.Error("publish must not be called")
	}
}

func TestRunPublish_Forbidden(t *testing.T) {
	fc := &recordingClient{}
	resp, body := run(t, fc, "Viewer", []string{"reactor1", "a"}, nil, "")
	assertError(t, resp, body, 403, "forbidden")
	if fc.calls != 0 {
		t.Error("publish must not be called")
	}
}

func TestRunPublish_TopicNotAllowed(t *testing.T) {
	fc := &recordingClient{}
	resp, body := run(t, fc, "Editor", []string{"other", "a"}, nil, "")
	assertError(t, resp, body, 403, "topic_not_allowed")
	if fc.calls != 0 {
		t.Error("publish must not be called")
	}
}

func TestRunPublish_PayloadTooLarge(t *testing.T) {
	fc := &recordingClient{}
	resp, body := run(t, fc, "Editor", []string{"reactor1", "a"}, []byte("123456789"), "")
	assertError(t, resp, body, 413, "payload_too_large")
	if fc.calls != 0 {
		t.Error("publish must not be called")
	}
}

func TestRunPublish_BrokerUnavailable(t *testing.T) {
	for _, err := range []error{mqtt.ErrNotConnected, errors.New("broker rejected")} {
		resp, body := run(t, &recordingClient{err: err}, "Editor", []string{"reactor1", "a"}, nil, "")
		assertError(t, resp, body, 502, "broker_unavailable")
	}
}

func TestRunPublish_BrokerTimeout(t *testing.T) {
	resp, body := run(t, &recordingClient{err: mqtt.ErrTimeout}, "Editor", []string{"reactor1", "a"}, nil, "")
	assertError(t, resp, body, 504, "broker_timeout")
}

func TestRunPublish_Accepted(t *testing.T) {
	fc := &recordingClient{}
	resp, body := run(t, fc, "Editor", []string{"reactor1", "a"}, []byte("42"), "req-1")
	if resp.Status != 202 {
		t.Fatalf("status = %d", resp.Status)
	}
	if fc.topic != "reactor1/a" || string(fc.payload) != "42" || fc.qos != 1 || !fc.retain ||
		fc.timeout != 1500*time.Millisecond {
		t.Errorf("client got %+v", fc)
	}
	if body["requestId"] != "req-1" || resp.Headers["X-Request-Id"][0] != "req-1" {
		t.Errorf("request id not echoed: %v", body["requestId"])
	}
	if body["topic"] != "reactor1/a" || body["qos"] != float64(1) || body["retain"] != true || body["bytes"] != float64(2) {
		t.Errorf("receipt = %v", body)
	}
	if _, err := time.Parse(time.RFC3339Nano, body["publishedAt"].(string)); err != nil {
		t.Errorf("publishedAt: %v", err)
	}
}

func TestRunPublish_GeneratesRequestID(t *testing.T) {
	for _, in := range []string{"", strings.Repeat("x", 65)} {
		resp, body := run(t, &recordingClient{}, "Editor", []string{"reactor1", "a"}, nil, in)
		id, _ := body["requestId"].(string)
		if resp.Status != 202 || id == "" || len(id) > 64 || id == in {
			t.Errorf("in=%q id=%q status=%d", in, id, resp.Status)
		}
	}
}
