# go-analyzer-no-mixed-struct-roles

`devbox run -- task check` runs every check: vet, golangci-lint (with exhaustruct,
which requires every field in every struct literal, and exhaustive, which requires
every constant of an enum in each switch on it), the custom analyzers and the
tests.

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and golangci-lint
reads the preset's `.config/.golangci.yml`. Change a check there, not here.

It builds on github.com/ianflanagan1/go-facts-struct-roles, which classifies
the structs, and the custom analyzers that the preset's `analyze` task runs. None of them is
published yet. Until they are, `go.work` (not committed, a symlink to `../../shared.go.work`, the workspace the Go projects in `~/projects/go` share) supplies them all from
`../struct-roles` and the other `../*` modules, this module's among them, and
`go.mod` has no `require` for struct-roles, because a `require` needs a
published version. Once struct-roles has a tagged release, run
`go get github.com/ianflanagan1/go-facts-struct-roles@<tag>`.

The preset's `analyze` task runs each analyzer, this one among them, with `go run` on
`./...`.
