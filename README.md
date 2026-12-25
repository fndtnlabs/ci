<div align="center">
  <h1>ci</h1>
  <p>Shared golangci-lint configuration, Task tasks, CI jobs, and repository checks for fndtn Go projects.</p>
</div>

**ci** holds what every fndtn Go project shares, so all of them lint, test, and look the same: the golangci-lint configuration, the [Task](https://taskfile.dev) tasks, the GitHub Actions jobs, and `standard`, a program that checks what a linter cannot see. `base.yml` enables every linter except the deprecated ones and those that reject good Go, and holds nothing specific to one project. A project names one release of this repository and keeps its own settings in `.golangci.local.yml`.

## Getting Started

Requirements: Go 1.27 or later, [Task](https://taskfile.dev) 3.51.1 or later, [yq](https://github.com/mikefarah/yq) v4, [golangci-lint](https://golangci-lint.run) v2.15.0, the release CI runs, and curl.

Include a release in the project's `Taskfile.yml`, pinned by the SHA-256 of its `go.yml`, and define `build`, which `ready` runs after `lint` and `test`:

```yaml
version: '3'

includes:
  go:
    taskfile: https://raw.githubusercontent.com/fndtnlabs/ci/v1.6.0/go.yml
    checksum: <sha256 of go.yml>
    flatten: true

tasks:
  build:
    cmds:
      - go build ./...
```

Print the checksum:

```sh
curl -fsSL https://raw.githubusercontent.com/fndtnlabs/ci/v1.6.0/go.yml | shasum -a 256
```

With the checksum pinned, Task runs the include without asking to trust it, in CI too, and fails if the file changes.

Call the jobs of the same release in `.github/workflows/ci.yml`:

```yaml
name: ci

on:
  push:
    branches: [main]
  pull_request:
  schedule:
    - cron: "17 4 * * 1"
  workflow_dispatch:

permissions:
  contents: read

jobs:
  go:
    uses: fndtnlabs/ci/.github/workflows/go.yml@v1.6.0
```

Write the project's own settings in `.golangci.local.yml`, at least the modules depguard allows:

```yaml
linters:
  settings:
    depguard:
      rules:
        modules:
          allow:
            - github.com/fndtnlabs/example
```

Add `/.task/` to `.gitignore`, and mark the generated configuration in `.gitattributes`, so GitHub folds it in pull requests:

```gitattributes
.golangci.yml linguist-generated=true
```

Run `task ready`, then commit `Taskfile.yml`, `ci.yml`, `.golangci.local.yml`, and the generated `.golangci.yml`.

## Usage

| Command | Description |
| --- | --- |
| `task lint-config` | Downloads the `base.yml` of the included release and merges `.golangci.local.yml` over it into `.golangci.yml` |
| `task fmt` | Runs `golangci-lint fmt ./...` |
| `task lint` | Runs `golangci-lint run ./...` and `standard` |
| `task standard` | Checks the root files, `go.mod`, the release and the inputs of the shared workflow, the pins of the actions, the names of the programs that tasks run, the documents, the layers, the program and its commands, the files every parser shares, the comments, the names of the tests, and the conformance suites |
| `task test` | Runs `go test -race ./...` |
| `task fuzz` | Fuzzes one target |
| `task ready` | Runs `lint`, `test`, and the project's `build` |

`fmt` and `lint` run `lint-config` first. Every task runs with the Go workspace off, as in CI; to use one, set `GOWORK` in the shell. Task downloads `go.yml` on every run; pass `--offline` to use the cached copy.

`standard` prints one problem per line, each with its way out, and fails when there is one:

```text
.gitignore: Add the line `/.task/`.
go.mod:12: Pin github.com/fndtnlabs/forma by the tag of a release, not by a commit.
```

In CI, a push or a pull request runs the tests, the linters, `standard`, and `govulncheck`, and fails when `go.mod` is not tidy or `.golangci.yml` is not what `lint-config` writes. The weekly run repeats `govulncheck` and fuzzes.

To move a project to another release, change the tag in `Taskfile.yml` and in `ci.yml` and run `task ready`. Task rejects the old checksum and prints the new one: review the release, put the new checksum in the include, and run `task ready` again.

## Options

`.golangci.local.yml` is merged over `base.yml`: lists are appended, and every other value is replaced. `lint-config` runs again only when `.golangci.local.yml` or the release changes.

golangci-lint warns about each exclusion that skipped nothing. Expect these warnings for the exclusions of `base.yml` that the project does not need; remove an exclusion of `.golangci.local.yml` that gets one.

The jobs take two inputs:

| Input | Default | Description |
| --- | --- | --- |
| `library` | `false` | Also tests on the current Go release, besides the one in `go.mod`. |
| `fuzz` | `[]` | JSON list of what the weekly run fuzzes, every fuzz function of the project, such as `[{"package": ".", "target": "FuzzParse"}]`. |

They also take one secret:

| Secret | Description |
| --- | --- |
| `token` | Reads the private fndtn modules that `go.mod` requires: a token with read access to the contents of their repositories. |

```yaml
jobs:
  go:
    uses: fndtnlabs/ci/.github/workflows/go.yml@v1.6.0
    secrets:
      token: ${{ secrets.MODULES_TOKEN }}
```

`task fuzz` takes three variables, as in `task fuzz TIME=1m`:

| Variable | Default | Description |
| --- | --- | --- |
| `PACKAGE` | `.` | Package that holds the target. |
| `TARGET` | `FuzzParse` | Fuzz function to run. |
| `TIME` | `10m` | How long to run it. |

## Development

This repository includes its own `go.yml`, so `task ready` runs the same gate here, with the local `base.yml` and the local `standard`. It also verifies the configuration against the golangci-lint schema when it changes.

To release, try the change in a project by pointing its include at the branch and running `task --force lint-config`, then tag the commit with the next `vX.Y.Z` and push the tag.

## Documentation

[AGENTS.md](AGENTS.md) describes where a check, a linter, or a task goes, and how a change reaches the other repositories.

## License

[MIT](LICENSE) © Lucas Castro
