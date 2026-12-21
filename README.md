# gomodbranch

A GitHub Action that fails when a `go.mod` dependency is pinned to a pseudo-version whose commit isn't on the dependency's default branch, or is replaced with such a commit. Pointing a branch at an unmerged dependency is fine while working on it, but it shouldn't be merged into the default branch, so by default the action only checks pull requests into the default branch.

Tagged versions and local path replacements are accepted. `maunium.net/go/mautrix` and `go.mau.fi/util` are always checked, including as indirect dependencies. Errors are reported as annotations on the `go.mod` line.

`replace` directives are checked against the replacement's repository and default branch. A replaced dependency is checked when either the original or the replacement path matches `modules`, even if it's indirect, so `github.com/beeper/*` covers forks like `github.com/slack-go/slack => github.com/beeper/slackgo`, which are expected on beeper/slackgo's default branch (`beeper`).

## Usage

```yaml
name: Dependency branches

on:
  pull_request:
    paths:
      - "**/go.mod"

jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: beeper/gomodbranch@main
```

With more modules and branch overrides:

```yaml
      - uses: beeper/gomodbranch@main
        with:
          token: ${{ secrets.BRIDGE_READ_TOKEN }}
          files: |
            go.mod
            pkg/go.mod
          modules: |
            go.mau.fi/mautrix-*
            github.com/beeper/*
          branches: |
            go.mau.fi/mautrix-discord=megadiscord
```

| Input | Default | Description |
|---|---|---|
| `files` | `go.mod` | `go.mod` files to check, one per line |
| `modules` | | Extra direct dependencies to check, one module path or `path.Match` pattern per line |
| `branches` | | Expected branch overrides, one `module=branch` per line. Otherwise the repository's default branch is used |
| `token` | `github.token` | Token for the GitHub API. Needs read access to private dependencies |
| `only-default-branch` | `true` | On `pull_request` events, skip pull requests that don't target the default branch |

Dependency repositories are found from the module path for `github.com` modules and from the `go-get` meta tag otherwise; only GitHub repositories are supported.

## Running locally

```sh
GITHUB_TOKEN=$(gh auth token) go run github.com/beeper/gomodbranch@latest -module 'go.mau.fi/mautrix-*' go.mod
```
