package plugin

import (
	"errors"
	"strings"
	"testing"
)

func TestParseTopicPath(t *testing.T) {
	valid := []struct {
		name   string
		levels []string
		want   string
	}{
		{"single", []string{"a"}, "a"},
		{"multi", []string{"home", "room", "light"}, "home/room/light"},
		{"dollar not first", []string{"a", "$b"}, "a/$b"},
		{"utf8", []string{"čaj", "x"}, "čaj/x"},
		{"exactly 1024 bytes", []string{strings.Repeat("a", 1024)}, strings.Repeat("a", 1024)},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseTopicPath(tc.levels)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}

	invalid := []struct {
		name   string
		levels []string
	}{
		{"nil", nil},
		{"plus", []string{"a", "+", "b"}},
		{"hash", []string{"a", "#"}},
		{"embedded plus", []string{"a+b"}},
		{"leading dollar", []string{"$SYS", "x"}},
		{"empty level", []string{"a", "", "b"}},
		{"leading slash", []string{"/a", "b"}},
		{"trailing slash", []string{"a", "b/"}},
		{"over 1024 bytes", []string{strings.Repeat("a", 1025)}},
		{"over 1024 bytes multibyte", []string{strings.Repeat("č", 513)}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseTopicPath(tc.levels)
			if err == nil || !errors.Is(err, errInvalidTopic) {
				t.Fatalf("want invalid_topic error, got %v", err)
			}
		})
	}
}

func TestMatchFilters(t *testing.T) {
	tests := []struct {
		name    string
		topic   string
		filters []string
		want    bool
	}{
		{"plus hit", "reactor1/jacket/setpoint/set", []string{"+/+/+/set"}, true},
		{"plus miss literal", "reactor1/jacket/setpoint/get", []string{"+/+/+/set"}, false},
		{"plus miss level count", "a/b/set", []string{"+/+/+/set"}, false},
		{"plus too many levels", "a/b/c/d/set", []string{"+/+/+/set"}, false},
		{"hash tail", "home/room/light", []string{"home/#"}, true},
		{"hash zero levels", "home", []string{"home/#"}, true},
		{"hash alone", "a/b", []string{"#"}, true},
		{"hash wrong prefix", "other/x", []string{"home/#"}, false},
		{"multi-level literal", "a/b/c", []string{"a/b/c"}, true},
		{"literal prefix only", "a/b/c", []string{"a/b"}, false},
		{"literal longer than topic", "a/b", []string{"a/b/c"}, false},
		{"empty nil", "a/b", nil, false},
		{"empty slice", "a/b", []string{}, false},
		{"one of several", "x/y", []string{"a/b", "x/+", "q/#"}, true},
		{"none of several", "z/y", []string{"a/b", "x/+", "q/#"}, false},
		{"malformed hash not final", "a/b", []string{"#/b"}, false},
		{"malformed hash prefix not final", "a/b/c", []string{"a/#/c"}, false},
		{"malformed embedded wildcard", "ab", []string{"a+"}, false},
		{"malformed embedded hash", "ab", []string{"a#"}, false},
		{"empty filter", "a", []string{""}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchFilters(tc.topic, tc.filters); got != tc.want {
				t.Fatalf("matchFilters(%q, %q) = %v; want %v", tc.topic, tc.filters, got, tc.want)
			}
		})
	}
}
