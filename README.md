# go-analyzer-no-mixed-struct-roles

A Go analyzer that reports struct types that mix the roles of a value, a record and a shell, and packages that declare values beside shells or records. It classifies structs with [go-facts-struct-roles](https://github.com/ianflanagan1/go-facts-struct-roles), whose README defines the terms below. Every classification comes from the code: nothing is opted in or out by comments, annotations or config.

In short: a struct the module declares is **empty** (no fields), a **record** (a field has a tag), a **value** (it has a parse function, `Parse…` or `parse…` returning `(T, error)`, or else it has no tag, no pointer-receiver method, no shell marker and no collection) or a **shell** (anything else). A field type is **value-safe** (basic types, project values, empty structs, sealed sum types, type parameters), a **shell marker** (pointers, funcs, chans, open interfaces, other modules' and standard-library types, project shells and records) or a **collection** (a slice or map).

## What it reports

- **A value with an unexported or blank field**: every field of a value is exported.
- **A value holding a collection**, a slice or map, unnamed or a project named type over one: a value holds no slice or map.
- **A value holding a shell marker**, which only a value pinned by its parse function can do: `Next *Job`, `Err error`, `At time.Time`, a project shell or record.
- **A value by shape with no parse function**: give it one, `Parse…` or `parse…`, returning `(T, error)`, or `(Pair[A, B], error)` for a generic `Pair`. One declared inside a function, which no parse function can return, is told to move to package level.
- **A record field** with no tag or an empty one, an unexported or blank one, or one holding a project type other than a record or an empty struct (`Port`, `[]Port`, `map[string]Port`, `*Handler`, a project interface), looking through unnamed and project named pointers, slices, maps and arrays. A record holds built-in, standard-library and other modules' types, other records, and slices, maps and pointers of these; its adapter converts to and from project types.
- **A method of a record**, with a value or a pointer receiver, in a test file or not, at each method's declaration. A record holds only plain data that an adapter reads or writes at a boundary, and struct-roles classifies a struct with a tag as a record before it looks at its methods, so a tagged shell such as a driven adapter would otherwise pass as one. Move the method to a shell that holds the record or, if the struct is a shell, remove its field tags.
- **A package that declares a value beside a shell or a record**, at each value's declaration, naming the first shell or record.
- **A generic value instantiated with a type argument that isn't value-safe**: spelled out, `Pair[[]int, int]`, `lib.Pair[time.Time, int]`, or made by instantiating a generic function whose parameters or results hold one, `parsePair([]string{}, 1)`.

These pass:

- A shell holding anything: maps, ports, unexported fields, standard-library types, and a struct whose only shell trait is a pointer-receiver method.
- A record holding pointers, slices and maps of standard-library and other modules' types and of other records, project named slices of records, `any` and funcs.
- Empty structs, anywhere: no rule applies to them, a value or record may hold them, and they don't make a package mixed.
- A package of shells and records.
- A record that embeds another record, and a shell with methods that holds a record.
- A value holding another package's value whose only parse function is unexported, which export data leaves out: its class comes from struct-roles' fact.
- A generic shell instantiated with anything.

Test files are read too: a struct a test file declares is reported like any other, and a parse function in a test file counts only for a struct a test file declares, so a struct declared outside tests still needs one outside. A pointer receiver on a value is reported by go-analyzer-no-value-mutation, and building a value outside its parse function by go-analyzer-no-value-construction-outside-parse-function.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-mixed-struct-roles/cmd/go-analyzer-no-mixed-struct-roles
go tool go-analyzer-no-mixed-struct-roles ./...
```

- **The pattern `./...`** reads the module's own packages. Its dependencies' types aren't the project's, so `all` would only check them against their own module.
- **Test files** are read too. Add `-test=false` to leave them out.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything. [go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2) runs it in one program with the other analyzers built on struct-roles.

## Known gaps

- A shell struct pointed to (`*orchestrator`) that holds a value in an exported field can be written by reflection-based libraries.
- Generic code from another module instantiated with a value type may build one through `reflect`.
- Immutable collections: values may not hold slices or maps at all until a first-party immutable collection module exists and the classifier recognises it.
- An instantiation is found where the type checker records one: a spelled-out type, or a generic function's parameters and results. A value struct instantiated only inside another generic function's body, from its type parameters (`Pair[[]T, int]` is caught, but `Pair[T, int]` in `f[T any]` called as `f[[]int]` is not), isn't.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
