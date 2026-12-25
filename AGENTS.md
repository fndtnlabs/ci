# ci

ci holds what every Go repository of fndtn shares: the golangci-lint configuration (`base.yml`), the tasks (`go.yml`), the CI jobs (`.github/workflows/go.yml`) and `standard`, which checks a repository against `GO_ARCHITECTURE.md`, the standard in the folder that holds the repositories.

## Principles

- **One change reaches every repository.** What a single repository needs goes in its own `.golangci.local.yml` or workflow, never here.
- **A wrong report is a bug of the checker.** `standard` reports only what the files decide; what needs judgement stays "review" in `GO_ARCHITECTURE.md`.
- **The document and its guard agree.** A rule changes in `GO_ARCHITECTURE.md` and here in the same work.

## Commands

- Finish only when `task ready` passes.
- One golden: `go test -run 'TestGoldens/^library$/^comments-body$' ./internal/standard`. Add `-update` to rewrite it from the output, then read the diff before keeping it.
- `standard` reads the working directory: to try a change on another repository, `go build -o <path> ./cmd/standard` and run `<path>` in its folder. After changing a check, do it for every repository and look at each report.

## Architecture

| What | Where |
| --- | --- |
| A check | `internal/standard/<subject>.go`, listed in `Check` |
| What the checks read (kind of repository, hand-written Go files) | `internal/standard/repository.go` |
| A linter, its settings, an exclusion every repository needs | `base.yml` |
| A task | `go.yml` |

- `Taskfile.yml` replaces `lint-config` and `standard`, the two tasks of `go.yml` that name a release, with versions that read this folder.
- `internal/standard/parser/` holds the test files every parser has, copied unchanged from forma. They end in `.txt` so that Go does not compile them.
- `standard` runs on the Go release of its caller: raise the `go` line of `go.mod` only together with the `go-version` that the workflow gives a library.

## Conventions

- A message is one sentence: what to do, then the reason or the exact text to write. The person who reads it has not read the standard.
- A new Go release changes `currentGo` and `oldestGo` in `internal/standard/module.go`, the versions in `.github/workflows/go.yml` and the table in `GO_ARCHITECTURE.md` together.

## Testing

- A fix starts with a test that fails without it.
- That test is a golden under `internal/standard/testdata/<kind>/`. `standard.txtar` is a whole repository of that kind without a problem; every other golden lists the files it changes there, and an empty section deletes a file.

## Workflow

- A repository gets a change only when its `Taskfile.yml` and `ci.yml` name the new tag, so a change here is finished with a tag `v<major>.<minor>.<patch>`.
- `.github/workflows/go.yml` names the version of each action in a comment beside its commit, and pins golangci-lint to the version that `base.yml` was written for.

## References

- `../GO_ARCHITECTURE.md`: the standard of every fndtn Go repository, kept in the folder that holds them. Read it before writing Go here.
