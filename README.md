# Conma

Conditional mapper for Go. A way to conditionally map data in an expressive way.

Use it to turn one slice into another when the result for an element depends on the elements around it, not just on the element itself. If you only need to match on equality, a plain Go map is simpler and faster.

## Install

```sh
go get github.com/ezraisw/conma
```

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

func main() {
	isError := condition.FieldCheck("Kind", condition.Eq("error"))

	// True if one of the two previous events is a restart.
	afterRestart := condition.Lookaround(
		condition.P(condition.FieldCheck("Kind", condition.Eq("restart"))),
		-1, // Step backwards, one element at a time.
		condition.WithMaxDist(2),
	)

	m := conma.New()
	m.Set(
		condition.And(isError, afterRestart),
		mapping.Value("startup noise"),
	)
	m.Set(
		condition.And(isError, condition.Not(afterRestart)),
		func(x interface{}) interface{} {
			return "investigate: " + x.(Event).Message
		},
	)

	labels := m.MapSlice([]interface{}{
		Event{Kind: "error", Message: "disk full"},
		Event{Kind: "restart"},
		Event{Kind: "error", Message: "connection refused"},
		Event{Kind: "info", Message: "ready"},
		Event{Kind: "error", Message: "timeout"},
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
| `FieldCheck("A.B", fn)` | `fn` returns true for the value at that path of struct fields or map keys |
| `And`, `Or`, `Not` | the combined conditions do |
| `LookBeforeAny`, `LookBeforeAll` | any or all of the elements before it match |
| `LookAfterAny`, `LookAfterAll` | any or all of the elements after it match |
| `Lookaround` | elements at a chosen step and distance match |

`Eq`, `DeepEq` and `Len` are ready-made functions for `Check` and `FieldCheck`. Use `DeepEq` for slices and maps, since `Eq` panics on types that Go cannot compare with `==`.

The `All` conditions need at least one element to look at, so `LookBeforeAll` never matches the first element and `LookAfterAll` never matches the last.
