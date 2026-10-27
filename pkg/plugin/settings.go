package plugin

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Role is a Grafana org role, ordered so a minimum-role check is a comparison.
type Role int

const (
	RoleViewer Role = iota + 1
	RoleEditor
	RoleAdmin
)

// ParseRole maps a Grafana role name (case-insensitive) to a Role.
func ParseRole(s string) (Role, error) {
	switch strings.ToLower(s) {
	case "viewer":
		return RoleViewer, nil
	case "editor":
		return RoleEditor, nil
	case "admin":
		return RoleAdmin, nil
	}
	return 0, fmt.Errorf("unknown role %q", s)
}

// AtLeast reports whether r grants at least the privileges of min.
func (r Role) AtLeast(min Role) bool { return r >= min }

// PublishSettings are the publish-specific keys of the data source jsonData.
type PublishSettings struct {
	QoS              byte
	Retain           bool
	TopicFilters     []string
	MinRole          Role
	AllowedUsers     []string
	MaxPayloadBytes  int
	PublishTimeoutMs int
	LogPayload       bool
}

// parsePublishSettings decodes the publish keys, applying defaults for absent ones.
func parsePublishSettings(raw json.RawMessage) (PublishSettings, error) {
	// Defaults are pre-filled; json.Unmarshal only overwrites keys that are present,
	// so an explicit false/0 survives without pointer fields.
	in := struct {
		QoS              byte     `json:"qos"`
		Retain           bool     `json:"retain"`
		TopicFilters     []string `json:"topicFilters"`
		MinRole          string   `json:"minRole"`
		AllowedUsers     []string `json:"allowedUsers"`
		MaxPayloadBytes  int      `json:"maxPayloadBytes"`
		PublishTimeoutMs int      `json:"publishTimeoutMs"`
		LogPayload       bool     `json:"logPayload"`
	}{QoS: 1, MinRole: "Editor", MaxPayloadBytes: 4096, PublishTimeoutMs: 5000, LogPayload: true}

	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &in); err != nil {
			return PublishSettings{}, fmt.Errorf("publish settings: %w", err)
		}
	}
	role, err := ParseRole(in.MinRole)
	if err != nil {
		return PublishSettings{}, fmt.Errorf("publish settings: %w", err)
	}
	if in.QoS > 2 {
		return PublishSettings{}, fmt.Errorf("publish settings: qos must be 0, 1 or 2, got %d", in.QoS)
	}
	return PublishSettings{
		QoS: in.QoS, Retain: in.Retain, TopicFilters: in.TopicFilters, MinRole: role,
		AllowedUsers: in.AllowedUsers, MaxPayloadBytes: in.MaxPayloadBytes,
		PublishTimeoutMs: in.PublishTimeoutMs, LogPayload: in.LogPayload,
	}, nil
}
