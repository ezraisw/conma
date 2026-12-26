# Conma

Conditional mapper for Go. A way to conditionally map data in an expressive way.

Use it to turn one slice into another when the result for an element depends on the elements around it, not just on the element itself. If you only need to match on equality, a plain Go map is simpler and faster.

## Install

```sh
go get github.com/ezraisw/conma
```

Conma needs Go 1.20 or later.

## Example

Label each error in a log, treating errors that come right after a restart differently:

```go
package main

import (
	"fmt"

	"github.com/ezraisw/conma"
	"github.com/ezraisw/conma/condition"
	"github.com/ezraisw/conma/mapping"
)

type Event struct {
	Kind    string
	Message string
}

func kind(e Event) string { return e.Kind }

func main() {
	isError := condition.Field(kind, condition.Eq("error"))

	// True if one of the two previous events is a restart.
	afterRestart := condition.Lookaround(
		condition.P(condition.Field(kind, condition.Eq("restart"))),
		-1, // Step backwards, one element at a time.
		condition.WithMaxDist(2),
	)

	// Maps a slice of Event to a slice of string.
	m := conma.New[Event, string]()
	m.Set(
		condition.And(isError, afterRestart),
		mapping.Value[Event]("startup noise"),
	)
	m.Set(
		condition.And(isError, condition.Not(afterRestart)),
		func(e Event) string {
			return "investigate: " + e.Message
		},
	)

	labels := m.MapSlice([]Event{
		{Kind: "error", Message: "disk full"},
		{Kind: "restart"},
		{Kind: "error", Message: "connection refused"},
		{Kind: "info", Message: "ready"},
		{Kind: "error", Message: "timeout"},
	})

	for _, label := range labels {
		fmt.Println(label)
	}
}
```

Output:

```text
investigate: disk full
startup noise
investigate: timeout
```

Every entry is tested against every element, so:

- An element that matches no entry is left out of the result, like the `restart` and `info` events above.
- An element that matches several entries produces one result for each, in the order the entries were added.

## Conditions

| Condition | Matches when |
| --- | --- |
| `Check(fn)` | `fn` returns true for the element |
| `Field(get, fn)` | `fn` returns true for the value that `get` returns for the element |
| `FieldCheck[T]("A.B", fn)` | `fn` returns true for the value at that path of struct fields or map keys |
| `And`, `Or`, `Not` | the combined conditions do |
| `LookBeforeAny`, `LookBeforeAll` | any or all of the elements before it match |
| `LookAfterAny`, `LookAfterAll` | any or all of the elements after it match |
| `Lookaround` | elements at a chosen step and distance match |

`Eq`, `DeepEq` and `Len` are ready-made functions for `Check`, `Field` and `FieldCheck`. Use `DeepEq` for slices and maps, since `Eq` only accepts types that Go can compare with `==`. `Len` cannot infer its type, so write it out, as in `Len[[]string](3)`.

`Eq("error")` only checks a plain `string`. For any other type, write the type out. Use `Eq[Kind]("error")` for a field declared with `type Kind string`, and `Eq[any]("error")` for the elements of a `[]any`.

The `All` conditions need at least one element to look at, so `LookBeforeAll` never matches the first element and `LookAfterAll` never matches the last.

## Mixed or dynamic data

Prefer `Field` when you know the element type, because the compiler then checks the field for you. The function you give it must handle nil pointers itself, otherwise it panics on them.

`FieldCheck` looks fields up by name at run time, which suits decoded JSON and slices that hold several types:

```go
m := conma.New[any, string]()
m.Set(
	condition.FieldCheck[any]("user.name", condition.Eq("john")),
	mapping.Value[any]("found john"),
)
```

`FieldCheck` does not match when the path does not exist, when it passes through a nil pointer, or when the value has a different type than `fn` accepts. Nothing reports a wrong type, so watch out for these cases:

- A number in decoded JSON is a `float64`, so use `Eq(5.0)` instead of `Eq(5)`.
- An array in decoded JSON is a `[]any`, so use `Len[any](3)`, which accepts every type, instead of `Len[[]string](3)`.
- A field declared with `type Kind string` is not a `string`, so use `Eq[Kind]("error")` instead of `Eq("error")`.

`Eq` panics when it compares two slices or two maps of the same type that are stored in an interface. This can happen with `Eq[any]`, and with structs that have an `any` field.
