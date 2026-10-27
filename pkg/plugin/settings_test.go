package plugin

import (
	"reflect"
	"testing"
)

func TestParsePublishSettings_Defaults(t *testing.T) {
	want := PublishSettings{QoS: 1, MinRole: RoleEditor, MaxPayloadBytes: 4096, PublishTimeoutMs: 5000, LogPayload: true}
	for _, raw := range []string{``, `{}`} {
		got, err := parsePublishSettings([]byte(raw))
		if err != nil {
			t.Fatalf("%q: %v", raw, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %+v, want %+v", raw, got, want)
		}
	}
}

func TestParsePublishSettings_Overrides(t *testing.T) {
	got, err := parsePublishSettings([]byte(`{"qos":0,"retain":true,"topicFilters":["a/+/set"],
		"minRole":"Admin","allowedUsers":["bob"],"maxPayloadBytes":10,"publishTimeoutMs":200,"logPayload":false}`))
	if err != nil {
		t.Fatal(err)
	}
	want := PublishSettings{
		QoS: 0, Retain: true, TopicFilters: []string{"a/+/set"}, MinRole: RoleAdmin,
		AllowedUsers: []string{"bob"}, MaxPayloadBytes: 10, PublishTimeoutMs: 200, LogPayload: false,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParsePublishSettings_Invalid(t *testing.T) {
	for _, raw := range []string{`{`, `{"minRole":"root"}`, `{"qos":3}`} {
		if _, err := parsePublishSettings([]byte(raw)); err == nil {
			t.Errorf("%s: expected error", raw)
		}
	}
}

func TestRole_AtLeast(t *testing.T) {
	if !RoleAdmin.AtLeast(RoleEditor) || !RoleEditor.AtLeast(RoleEditor) || RoleViewer.AtLeast(RoleEditor) {
		t.Error("unexpected role ordering")
	}
}
