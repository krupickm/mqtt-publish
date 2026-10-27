package plugin

import (
	"errors"
	"strings"
)

// maxTopicBytes is the MQTT limit on a UTF-8 encoded topic name.
const maxTopicBytes = 1024

// errInvalidTopic is the sentinel for every topic rule violation. The pipeline
// matches it with errors.Is and answers 400 with error code errCodeInvalidTopic.
var errInvalidTopic = errors.New("invalid_topic")

// errCodeInvalidTopic is the spec's error code for HTTP responses.
const errCodeInvalidTopic = "invalid_topic"

func invalidTopic(reason string) error {
	return &topicError{reason: reason}
}

// topicError wraps errInvalidTopic with a human-readable reason.
type topicError struct{ reason string }

func (e *topicError) Error() string        { return errCodeInvalidTopic + ": " + e.reason }
func (e *topicError) Is(target error) bool { return target == errInvalidTopic }

// parseTopicPath joins already-split path levels into a concrete MQTT topic.
// Publish topics are never filters, so wildcards are rejected.
func parseTopicPath(levels []string) (string, error) {
	if len(levels) == 0 {
		return "", invalidTopic("empty topic")
	}
	for i, l := range levels {
		switch {
		case l == "":
			return "", invalidTopic("empty level")
		case strings.ContainsAny(l, "+#"):
			return "", invalidTopic("wildcard in topic")
		case i == 0 && strings.HasPrefix(l, "$"):
			return "", invalidTopic("reserved $ topic")
		}
	}
	topic := strings.Join(levels, "/")
	// Levels cannot contain "/" from a split path, but guard against callers
	// passing a level with embedded slashes.
	if strings.HasPrefix(topic, "/") || strings.HasSuffix(topic, "/") {
		return "", invalidTopic("leading or trailing slash")
	}
	if len(topic) > maxTopicBytes {
		return "", invalidTopic("topic too long")
	}
	return topic, nil
}

// matchFilters reports whether topic matches at least one allow-list filter
// (MQTT 3.1.1 semantics). Empty filters deny everything. Malformed filters
// never match.
func matchFilters(topic string, filters []string) bool {
	levels := strings.Split(topic, "/")
	for _, f := range filters {
		if matchFilter(levels, f) {
			return true
		}
	}
	return false
}

func matchFilter(topic []string, filter string) bool {
	if filter == "" {
		return false
	}
	fl := strings.Split(filter, "/")
	// Validate first so a malformed filter cannot match via an earlier prefix.
	for i, l := range fl {
		if strings.Contains(l, "#") && (l != "#" || i != len(fl)-1) {
			return false
		}
		if strings.Contains(l, "+") && l != "+" {
			return false
		}
	}
	for i, l := range fl {
		if l == "#" {
			return true // absorbs zero or more remaining levels
		}
		if i >= len(topic) || (l != "+" && l != topic[i]) {
			return false
		}
	}
	return len(fl) == len(topic)
}
