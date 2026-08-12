# Bahrain Piscine Exercises

## Overview

This repository is a collection of independent Go and shell exercises. It is
not one application with a shared runtime flow. Root-level Go files form a
reusable `piscine` package, while many subdirectories are separate command-line
programs with their own `main` package.

The exercises cover basic output, numeric algorithms, recursion, string and
slice manipulation, higher-order functions, pointers, linked lists, sorting,
command-line argument handling, file access, and shell pipelines.

## Organization

- Root `*.go` files implement functions in package `piscine`, including
  factorial and power functions, prime checks, string conversion, ranges,
  sorting, functional helpers, and linked-list operations.
- `boolean/`, `comcheck/`, `displayfile/`, `doop/`, `nbrconvertalpha/`,
  `point/`, `printalphabet/`, `printdigits/`, `printparams/`,
  `printprogramname/`, `printreversealphabet/`, `revparams/`, `sortparams/`,
  `sudoko/`, and `ztail/` contain separate command exercises.
- `test/test.go` is a manual driver for `AdvancedSortWordArr`; it is not an
  automated test suite.
- `hello.sh`, `myfamily.sh`, `to-git-or-not-to-git.sh`, and `who-are-you.sh`
  are standalone shell exercises.
- `look` and `mastertheLS` are extensionless shell command snippets.

Because these files represent separate assignments, consumers should run or
inspect the specific exercise they need rather than expecting a single main
program at the repository root.

## Prerequisites

- Go 1.22.5 or a compatible newer Go release
- Network access on the first Go dependency download for
  `github.com/01-edu/z01`
- A POSIX-compatible shell for the shell exercises
- `curl`, `jq`, and network access for the scripts that query the Reboot01
  superhero data endpoint
- `HERO_ID` set in the environment when running `myfamily.sh`

## Run Examples

Run an individual command package from the repository root:

```sh
go run ./doop 12 + 7
go run ./displayfile README.md
go run ./printparams first second
```

The first command prints `19`. The manual sorting driver can be run separately:

```sh
go run ./test
```

Run a shell exercise with the shell explicitly:

```sh
sh hello.sh
HERO_ID=70 sh myfamily.sh
```

The data-querying shell scripts depend on the remote endpoint remaining
available.

## Build

Compile-check the root `piscine` library package:

```sh
go build .
```

Build an individual command to a path that does not conflict with its source
directory:

```sh
go build -o /tmp/doop ./doop
/tmp/doop 12 + 7
```

`sudoko/main.go` currently defines `a()` instead of `main()`, so that directory
does not build as an executable without a source change.

## Tests

The repository contains no `_test.go` files and has no repository-wide
assertion-based test suite. The root package can be compile-checked with:

```sh
go test .
```

Use the individual command examples and `go run ./test` as manual smoke checks.
