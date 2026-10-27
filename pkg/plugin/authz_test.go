package plugin

import (
	"errors"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func TestAuthorize(t *testing.T) {
	u := func(login, role string) *backend.User { return &backend.User{Login: login, Role: role} }
	tests := []struct {
		name    string
		user    *backend.User
		min     Role
		allowed []string
		ok      bool
	}{
		{"viewer below editor", u("a", "Viewer"), RoleEditor, nil, false},
		{"editor meets editor", u("a", "Editor"), RoleEditor, nil, true},
		{"admin above editor", u("a", "Admin"), RoleEditor, nil, true},
		{"editor below admin", u("a", "Editor"), RoleAdmin, nil, false},
		{"admin meets admin", u("a", "Admin"), RoleAdmin, nil, true},
		{"role case-insensitive", u("a", "editor"), RoleEditor, nil, true},
		{"listed user", u("alice", "Editor"), RoleEditor, []string{"bob", "alice"}, true},
		{"unlisted user", u("carol", "Editor"), RoleEditor, []string{"bob", "alice"}, false},
		{"listed but role too low", u("alice", "Viewer"), RoleEditor, []string{"alice"}, false},
		{"login is case-sensitive", u("Alice", "Editor"), RoleEditor, []string{"alice"}, false},
		{"empty login with list", u("", "Editor"), RoleEditor, []string{""}, false},
		{"empty login without list", u("", "Editor"), RoleEditor, nil, true},
		{"nil user", nil, RoleViewer, nil, false},
		{"empty role", u("alice", ""), RoleViewer, nil, false},
		{"bogus role", u("alice", "superuser"), RoleViewer, nil, false},
		{"no role (Grafana None)", u("alice", "None"), RoleViewer, nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := authorize(tc.user, PublishSettings{MinRole: tc.min, AllowedUsers: tc.allowed})
			if tc.ok {
				if err != nil {
					t.Fatalf("want nil, got %v", err)
				}
				return
			}
			if !errors.Is(err, errForbidden) {
				t.Fatalf("want errForbidden, got %v", err)
			}
		})
	}
}
