package plugin

import (
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// maxAuditPayloadBytes caps the payload copy written to the audit line.
const maxAuditPayloadBytes = 256

// auditRecord is everything one audit line needs.
type auditRecord struct {
	reqID      string
	login      string
	role       string
	dsUID      string
	topic      string
	qos        byte
	retain     bool
	size       int
	payload    []byte
	logPayload bool
	result     string
	latency    time.Duration // broker wait; 0 when rejected before publishing
}

// auditFields builds the key/value pairs of the audit line. The payload is
// truncated and included only when logPayload is set.
func auditFields(a auditRecord) []any {
	kv := []any{
		"requestId", a.reqID,
		"user", a.login,
		"role", a.role,
		"dsUid", a.dsUID,
		"topic", a.topic,
		"qos", a.qos,
		"retain", a.retain,
		"bytes", a.size,
	}
	if a.logPayload {
		p := a.payload
		if len(p) > maxAuditPayloadBytes {
			p = p[:maxAuditPayloadBytes]
		}
		kv = append(kv, "payload", string(p))
	}
	return append(kv, "result", a.result, "latencyMs", a.latency.Milliseconds())
}

// audit writes exactly one structured log line; the SDK logger adds the time.
func audit(a auditRecord) {
	log.DefaultLogger.Info("publish", auditFields(a)...)
}
