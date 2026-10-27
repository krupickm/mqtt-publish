package plugin

import (
	"context"
	"net/http"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

const (
	errCodeNotFound         = "not_found"
	errCodeMethodNotAllowed = "method_not_allowed"
)

// CallResource routes resource requests: only POST publish/{topic levels}.
func (d *Datasource) CallResource(ctx context.Context, req *backend.CallResourceRequest,
	sender backend.CallResourceResponseSender,
) error {
	segments := strings.Split(req.Path, "/")
	if segments[0] != "publish" {
		return sender.Send(errorResponse(http.StatusNotFound, errCodeNotFound, "Zdroj nenalezen.", resolveRequestID("")))
	}
	if req.Method != http.MethodPost {
		return sender.Send(errorResponse(http.StatusMethodNotAllowed, errCodeMethodNotAllowed,
			"Metoda není povolena.", resolveRequestID("")))
	}

	// ASSUMPTION (D2, verify live in WP2.8): Grafana hands us the path already
	// decoded and with an encoded %2F still intact as one segment, so the
	// segments are passed through as topic levels unchanged.
	levels := segments[1:]

	return sender.Send(d.runPublish(ctx, req.PluginContext.User, d.Settings, levels, req.Body, requestIDHeader(req.Headers)))
}

// requestIDHeader looks up X-Request-Id case-insensitively; the map keys are
// not canonicalised by the SDK.
func requestIDHeader(h map[string][]string) string {
	for k, v := range h {
		if strings.EqualFold(k, "X-Request-Id") && len(v) > 0 {
			return v[0]
		}
	}
	return ""
}
