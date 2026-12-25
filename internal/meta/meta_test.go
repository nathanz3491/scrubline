package meta

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	module := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: v}}
	}
	cases := []struct {
		name    string
		stamped string
		info    *debug.BuildInfo
		want    string
	}{
		{"release binary keeps its stamp", "0.1.1", module("v9.9.9"), "0.1.1"},
		{"go install uses the module version", "dev", module("v0.1.1"), "0.1.1"},
		{"go run reports no real version", "dev", module("(devel)"), "dev"},
		{"empty module version", "dev", module(""), "dev"},
		{"no build info", "dev", nil, "dev"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveVersion(c.stamped, c.info); got != c.want {
				t.Errorf("resolveVersion(%q) = %q, want %q", c.stamped, got, c.want)
			}
		})
	}
}
