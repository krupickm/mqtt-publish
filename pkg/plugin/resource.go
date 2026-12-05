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
		return sender.Send(errorResponse(http.StatusNotFound, errCodeNotFound, "Resource not found.", resolveRequestID("")))
	}
	if req.Method != http.MethodPost {
		return sender.Send(errorResponse(http.StatusMethodNotAllowed, errCodeMethodNotAllowed,
			"Method not allowed.", resolveRequestID("")))
	}

	// D2 (confirmed live in WP2.8 against Grafana 13.2.0): Grafana percent-decodes
	// the resource path before CallResource, INCLUDING %2F -> "/". So we split the
	// already-decoded path on "/": a %2F arrives as a level separator, not a literal
	// slash inside a level. That matches MQTT, where "/" is always the level
	// separator, so a literal "/" within a single level is intentionally not
	// representable (and a valid MQTT level never contains one).
	levels := segments[1:]

	// Path excludes the query; URL is the full forwarded URL.
	_, rawQuery, _ := strings.Cut(req.URL, "?")

	return sender.Send(d.runPublish(ctx, req.PluginContext.User, d.Settings, levels, rawQuery, req.Body, requestIDHeader(req.Headers)))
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
