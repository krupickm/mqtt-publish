package plugin

import (
	"context"
	"encoding/json"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/krupickm/mqttpublish-datasource/pkg/mqtt"
)

// QueryData is deliberately not implemented: the plugin is write-only.
var (
	_ backend.CheckHealthHandler    = (*Datasource)(nil)
	_ instancemgmt.InstanceDisposer = (*Datasource)(nil)
	_ backend.CallResourceHandler   = (*Datasource)(nil)
)

// NewDatasource creates a new datasource instance.
func NewDatasource(ctx context.Context, s backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	opts, err := getDatasourceSettings(s)
	if err != nil {
		return nil, err
	}

	// Parsed once and fixed per instance; a bad config fails the instance load
	// (before any broker connection is opened).
	settings, err := parsePublishSettings(s.JSONData)
	if err != nil {
		return nil, err
	}

	client, err := mqtt.NewClient(ctx, *opts, s)
	if err != nil {
		return nil, err
	}

	return &Datasource{UID: s.UID, Client: client, Settings: settings}, nil
}

type Datasource struct {
	UID      string
	Client   mqtt.Client
	Settings PublishSettings
}

// Dispose is called by the SDK when settings change; it closes the broker connection.
func (d *Datasource) Dispose() {
	d.Client.Dispose()
}

func getDatasourceSettings(s backend.DataSourceInstanceSettings) (*mqtt.Options, error) {
	opts := &mqtt.Options{}

	if err := json.Unmarshal(s.JSONData, opts); err != nil {
		return nil, err
	}

	secrets := s.DecryptedSecureJSONData
	if v, ok := secrets["password"]; ok {
		opts.Password = v
	}
	if v, ok := secrets["tlsClientCert"]; ok {
		opts.TLSClientCert = v
	}
	if v, ok := secrets["tlsClientKey"]; ok {
		opts.TLSClientKey = v
	}
	if v, ok := secrets["tlsCACert"]; ok {
		opts.TLSCACert = v
	}

	return opts, nil
}
