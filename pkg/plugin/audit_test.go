package plugin

import (
	"strings"
	"testing"
	"time"
)

func kvMap(t *testing.T, kv []any) map[string]any {
	t.Helper()
	if len(kv)%2 != 0 {
		t.Fatalf("odd kv length %d", len(kv))
	}
	m := map[string]any{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return m
}

func okRecord() auditRecord {
	return auditRecord{
		reqID: "r1", login: "alice", role: "Editor", dsUID: "ds1", topic: "a/b", qos: 1, retain: true,
		size: 3, payload: []byte("abc"), logPayload: true, result: "ok",
		latency: 42 * time.Millisecond,
	}
}

func TestAuditFieldsAccepted(t *testing.T) {
	m := kvMap(t, auditFields(okRecord()))
	want := map[string]any{
		"requestId": "r1", "user": "alice", "role": "Editor", "dsUid": "ds1",
		"topic": "a/b", "qos": byte(1), "retain": true, "bytes": 3, "payload": "abc", "result": "ok", "latencyMs": int64(42),
	}
	if len(m) != len(want) {
		t.Fatalf("got %v", m)
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v, want %v", k, m[k], v)
		}
	}
}

func TestAuditFieldsTruncatesPayload(t *testing.T) {
	r := okRecord()
	r.payload = []byte(strings.Repeat("x", 1000))
	r.size = 1000
	m := kvMap(t, auditFields(r))
	if got := m["payload"].(string); len(got) != 256 {
		t.Errorf("payload len = %d, want 256", len(got))
	}
	if m["bytes"] != 1000 {
		t.Errorf("bytes = %v, want full size 1000", m["bytes"])
	}
}

func TestAuditFieldsOmitsPayloadWhenNotLogged(t *testing.T) {
	r := okRecord()
	r.logPayload = false
	m := kvMap(t, auditFields(r))
	if _, ok := m["payload"]; ok {
		t.Error("payload must be omitted")
	}
	if len(m) != 10 {
		t.Errorf("other fields dropped: %v", m)
	}
}

func TestAuditFieldsRejected(t *testing.T) {
	r := okRecord()
	r.result, r.latency, r.logPayload = errCodeForbidden, 0, false
	m := kvMap(t, auditFields(r))
	if m["result"] != "forbidden" || m["latencyMs"] != int64(0) || m["dsUid"] != "ds1" {
		t.Errorf("got %v", m)
	}
}
