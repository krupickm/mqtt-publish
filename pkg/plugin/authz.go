package plugin

import (
	"errors"
	"slices"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// errForbidden is the sentinel for caller authorization failures. The pipeline
// matches it with errors.Is and answers 403 with error code errCodeForbidden.
// It is distinct from the topic allow-list's topic_not_allowed.
var errForbidden = errors.New("forbidden")

// errCodeForbidden is the spec's error code for HTTP responses.
const errCodeForbidden = "forbidden"

func forbidden(reason string) error {
	return &forbiddenError{reason: reason}
}

// forbiddenError wraps errForbidden with a human-readable reason.
type forbiddenError struct{ reason string }

func (e *forbiddenError) Error() string        { return errCodeForbidden + ": " + e.reason }
func (e *forbiddenError) Is(target error) bool { return target == errForbidden }

// authorize checks the caller's role against minRole and, if configured, the
// caller's Grafana login against allowedUsers. It fails closed: a missing user
// or an unknown role is denied.
func authorize(user *backend.User, settings PublishSettings) error {
	if user == nil {
		return forbidden("no caller identity")
	}
	role, err := ParseRole(user.Role)
	if err != nil {
		return forbidden("unknown caller role")
	}
	if !role.AtLeast(settings.MinRole) {
		return forbidden("role below minimum")
	}
	// Exact, case-sensitive match: logins are identifiers, and an empty login
	// must never match.
	if len(settings.AllowedUsers) > 0 && (user.Login == "" || !slices.Contains(settings.AllowedUsers, user.Login)) {
		return forbidden("user not allowed")
	}
	return nil
}
