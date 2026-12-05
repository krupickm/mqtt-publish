package plugin

import (
	"context"
	"net/http"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

type fakeSender struct{ resp *backend.CallResourceResponse }

func (f *fakeSender) Send(r *backend.CallResourceResponse) error { f.resp = r; return nil }

func callResource(t *testing.T, fc *recordingClient, method, path string, headers map[string][]string) *backend.CallResourceResponse {
	t.Helper()
	d := &Datasource{Client: fc, Settings: testSettings()}
	s := &fakeSender{}
	req := &backend.CallResourceRequest{
		PluginContext: backend.PluginContext{User: &backend.User{Login: "bob", Role: "Editor"}},
		Method:        method, Path: path, Body: []byte("on"), Headers: headers,
	}
	if err := d.CallResource(context.Background(), req, s); err != nil {
		t.Fatal(err)
	}
	if s.resp == nil {
		t.Fatal("nothing sent")
	}
	return s.resp
}

func TestCallResource_PublishAccepted(t *testing.T) {
	fc := &recordingClient{}
	resp := callResource(t, fc, http.MethodPost, "publish/reactor1/b/c", nil)
	if resp.Status != http.StatusAccepted {
		t.Fatalf("status = %d, body %s", resp.Status, resp.Body)
	}
	if fc.calls != 1 || fc.topic != "reactor1/b/c" {
		t.Fatalf("calls=%d topic=%q", fc.calls, fc.topic)
	}
}

func TestCallResource_MethodNotAllowed(t *testing.T) {
	fc := &recordingClient{}
	resp := callResource(t, fc, http.MethodGet, "publish/reactor1/b", nil)
	if resp.Status != http.StatusMethodNotAllowed || fc.calls != 0 {
		t.Fatalf("status=%d calls=%d", resp.Status, fc.calls)
	}
}

func TestCallResource_NotFound(t *testing.T) {
	for _, path := range []string{"status", ""} {
		fc := &recordingClient{}
		resp := callResource(t, fc, http.MethodPost, path, nil)
		if resp.Status != http.StatusNotFound || fc.calls != 0 {
			t.Fatalf("path %q: status=%d calls=%d", path, resp.Status, fc.calls)
		}
	}
}

func TestCallResource_RequestIDEchoed(t *testing.T) {
	resp := callResource(t, &recordingClient{}, http.MethodPost, "publish/reactor1/b",
		map[string][]string{"x-request-id": {"abc-123"}})
	if got := resp.Headers["X-Request-Id"]; len(got) != 1 || got[0] != "abc-123" {
		t.Fatalf("headers = %v", resp.Headers)
	}
}

func TestCallResource_QueryOverride(t *testing.T) {
	fc := &recordingClient{}
	d := &Datasource{Client: fc, Settings: testSettings()}
	s := &fakeSender{}
	req := &backend.CallResourceRequest{
		PluginContext: backend.PluginContext{User: &backend.User{Login: "bob", Role: "Editor"}},
		Method:        http.MethodPost, Path: "publish/reactor1/a", URL: "publish/reactor1/a?qos=0&retain=false", Body: []byte("on"),
	}
	if err := d.CallResource(context.Background(), req, s); err != nil {
		t.Fatal(err)
	}
	if s.resp.Status != http.StatusAccepted || fc.qos != 0 || fc.retain {
		t.Fatalf("status %d qos %d retain %v", s.resp.Status, fc.qos, fc.retain)
	}
}
