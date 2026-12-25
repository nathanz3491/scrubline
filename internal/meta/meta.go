// Package meta holds every project-identifying string in one place, so that
// retargeting the project (different org, different repo, vendored into a
// subdirectory) is a find-replace here plus .goreleaser.yaml, not a restructure.
package meta

import (
	"runtime/debug"
	"strings"
)

const (
	// Name is the binary name and the name used in all user-facing output.
	Name = "scrubline"

	// Org and Repo identify the upstream project.
	Org  = "nathanz3491"
	Repo = "scrubline"

	// ModulePath is the Go module path; must match go.mod.
	ModulePath = "github.com/" + Org + "/" + Repo

	// RepoURL is the project home, used in help output and error messages.
	RepoURL = "https://" + ModulePath

	// RefNamespace is the git ref namespace snapshots are written under.
	// Everything scrubline stores in a user's repository lives here.
	RefNamespace = "refs/" + Name

	// TimelineRef is the ref whose commit history is the snapshot timeline.
	TimelineRef = RefNamespace + "/timeline"

	// StateDir is the directory inside .git where scrubline keeps its index
	// cache, pending label, and lock file.
	StateDir = Name
)

// unstamped is what Version holds when the linker did not set it.
const unstamped = "dev"

// Version is overwritten at build time via -ldflags "-X .../meta.Version=x".
// Read it through DisplayVersion, which also covers builds without the flag.
var Version = unstamped

// DisplayVersion is the version to show a user. Release binaries are stamped by
// the linker; `go install module@version` passes no ldflags, so for those the
// version comes from the module information Go embeds in the binary.
func DisplayVersion() string {
	info, _ := debug.ReadBuildInfo()
	return resolveVersion(Version, info)
}

func resolveVersion(stamped string, info *debug.BuildInfo) string {
	if stamped != unstamped || info == nil {
		return stamped
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		// Release stamps carry no leading v, so drop it here to match.
		return strings.TrimPrefix(v, "v")
	}
	return stamped
}
