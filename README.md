# GoSVM

<!-- markdownlint-disable MD033 -->
<img src="./docs/asset/mascot.png" alt="Mascot" width="600">
<!-- markdownlint-restore -->

> Time forks perpetually toward innumerable futures.
>
> -- Jorge Luis Borges, The Garden of Forking Paths (1941)

Yet Another Go Symbolic Virtual Machine based on Alexey Menshutin course.

## Prepare

Enter the Nix development shell.

```sh
nix develop
```

I recommend using Zed editor.

```sh
zed .
```

Install precommit hooks.

```sh
pre-commit install
```

## Test

```sh
# Linter
pre-commit run --all-files

# Integration Tests
pre-commit run gosvm-test --all-files --hook-stage manual -v
```

## Build

```sh
go build -o ./gosvm ./cmd/gosvm
```

## Run

```sh
# Dry run
./gosvm -function-re simpleLoop < internal/examples/hw1/test_functions.go

# See interpretation
./gosvm -function-re simpleLoop -seed 2 -limit 16 -print-smt < internal/examples/hw1/test_functions.go

# See paths only
./gosvm -function-re simpleLoop -limit 16 -print-path internal/examples/hw1/test_functions.go
```

## Architecture

```sh
cmd/gosvm       # CLI application
internal/
  event         # observer, e.g. on execution exit, panic, unsat...
  examples      # test cases
  gosmt         # an translation from SSA values to SMT expressions
  interpreter   # interpret :: State -> [State]
  scheduler     # path selector (random is used)
  smt           # wrapper of Z3
  ssa           # wrapper of tools/go/ssa
  state         # execution state (context) definition
  svm           # a facade and GoSVM entrypoint
  ut            # unit test generator
```

## Learning

See the [course/README.md](course/README.md).

## References

- <https://github.com/CaelmBleidd/symbolic_execution_2026>
