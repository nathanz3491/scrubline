# scrubline

An undo timeline for the working tree your agent is editing.

**This package is not published, so do not run `npx scrubline` or
`npm install scrubline`.** The `scrubline` name on the npm registry belongs to
an unrelated project. Install the real thing with:

```sh
curl -fsSL https://raw.githubusercontent.com/nathanz3491/scrubline/main/install.sh | sh
```

Full documentation: <https://github.com/nathanz3491/scrubline>

## What this package is

A shim, not a second implementation. `scrubline` is a single static Go binary;
this package downloads the build that matches your platform from the project's
GitHub releases, checks it against the published `checksums.txt`, and hands
every invocation straight to it.

It has no dependencies. The binary is fetched at install time when npm is
allowed to run install scripts, and otherwise on first use — which is the path
`npx` takes, since it never runs them.

## Maintainers

Publishing is on hold until the package has a name we own. When it does, its
version must match a release tag, because that is where the binary comes from.

To test it against a local build, without touching the registry:

```sh
goreleaser release --snapshot --clean
cd npm && npm pack
cd /tmp && npm init -y
SCRUBLINE_BASE_URL="file://$OLDPWD/dist" SCRUBLINE_VERSION=v0.1.0-snapshot \
  npx --yes --package /path/to/scrubline-0.1.0.tgz -- scrubline version
```
