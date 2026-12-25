package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stubCurl puts a fake curl on PATH that answers the HEAD request install.sh
// uses to resolve the latest version, and fails every download. Resolving the
// version is the only part under test here, so there is nothing to serve.
const stubCurl = `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "-fsSLI" ]; then
    printf '%s' "$STUB_LOCATION"
    exit 0
  fi
done
exit 22
`

// TestInstallScriptRejectsNonTagVersion covers the failure the installer used
// to hide. GitHub redirects /releases/latest to /releases when a repository has
// no releases at all, so the last path segment -- which is how install.sh reads
// the version without an API token -- comes back as the literal "releases".
// Before this was checked, the installer built
// .../releases/download/releases/scrubline_darwin_arm64.tar.gz and reported a
// 404, which looks like a broken download rather than a missing release.
func TestInstallScriptRejectsNonTagVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("install.sh is a POSIX shell script")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("needs a POSIX shell")
	}

	script, err := filepath.Abs("install.sh")
	if err != nil {
		t.Fatal(err)
	}

	stubDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(stubDir, "curl"), []byte(stubCurl), 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(t *testing.T, location string) (string, error) {
		t.Helper()
		cmd := exec.Command(sh, script)
		cmd.Env = append(os.Environ(),
			"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
			"STUB_LOCATION="+location,
			"SCRUBLINE_INSTALL_DIR="+t.TempDir(),
		)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	t.Run("no release published", func(t *testing.T) {
		out, err := run(t, "https://github.com/nathanz3491/scrubline/releases")
		if err == nil {
			t.Fatalf("expected a non-zero exit, got success:\n%s", out)
		}
		if !strings.Contains(out, "no release published yet") {
			t.Errorf("want a 'no release published yet' message, got:\n%s", out)
		}
		if strings.Contains(out, "releases/download/releases") {
			t.Errorf("installer still built a download URL from a non-tag version:\n%s", out)
		}
	})

	// The guard must not reject a real tag: the same code path has to keep
	// working, so check it gets as far as requesting the right archive URL.
	t.Run("real tag", func(t *testing.T) {
		out, err := run(t, "https://github.com/nathanz3491/scrubline/releases/tag/v1.2.3")
		if err == nil {
			t.Fatalf("expected the stubbed download to fail, got success:\n%s", out)
		}
		if !strings.Contains(out, "scrubline v1.2.3 for ") {
			t.Errorf("want the resolved version echoed, got:\n%s", out)
		}
		if !strings.Contains(out, "releases/download/v1.2.3/scrubline_") {
			t.Errorf("want a download from the v1.2.3 tag, got:\n%s", out)
		}
	})
}
