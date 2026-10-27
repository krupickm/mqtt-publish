package plugin

import (
	"context"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

type fakeClient struct{ connected bool }

func (f fakeClient) IsConnected() bool { return f.connected }
func (f fakeClient) Publish(string, []byte, byte, bool, time.Duration) error {
	return nil
}
func (f fakeClient) Dispose() {}

func TestGetDatasourceSettings(t *testing.T) {
	opts, err := getDatasourceSettings(backend.DataSourceInstanceSettings{
		JSONData: []byte(`{"uri":"tcp://b:1883","username":"u","clientID":"c","tlsSkipVerify":true}`),
		DecryptedSecureJSONData: map[string]string{
			"password": "p", "tlsCACert": "ca", "tlsClientCert": "crt", "tlsClientKey": "key",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if opts.URI != "tcp://b:1883" || opts.Username != "u" || opts.ClientID != "c" || !opts.TLSSkipVerify ||
		opts.Password != "p" || opts.TLSCACert != "ca" || opts.TLSClientCert != "crt" || opts.TLSClientKey != "key" {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestCheckHealth(t *testing.T) {
	for _, tc := range []struct {
		connected bool
		status    backend.HealthStatus
		msg       string
	}{
		{true, backend.HealthStatusOk, "MQTT Connected"},
		{false, backend.HealthStatusError, "MQTT Disconnected"},
	} {
		res, err := (&Datasource{Client: fakeClient{tc.connected}}).CheckHealth(context.Background(), &backend.CheckHealthRequest{})
		if err != nil || res.Status != tc.status || res.Message != tc.msg {
			t.Errorf("connected=%v: got %+v, %v", tc.connected, res, err)
		}
	}
}

func TestNewDatasource_InvalidPublishSettingsFails(t *testing.T) {
	// Invalid minRole must fail instance creation before any broker connection.
	_, err := NewDatasource(context.Background(), backend.DataSourceInstanceSettings{
		JSONData: []byte(`{"uri":"tcp://127.0.0.1:1","minRole":"nonsense"}`),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
