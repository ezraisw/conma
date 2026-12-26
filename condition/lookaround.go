package condition

type (
	lookaroundCond[T any] struct {
		lookaroundConfig
		fn       LookaroundCondFunc[T]
		interval int
	}

	// Kept apart from lookaroundCond so that options do not need a type parameter.
	lookaroundConfig struct {
		maxDist   int
		startDist int
		all       bool
	}

	LookaroundOption          func(c *lookaroundConfig)
	LookaroundCondFunc[T any] func(x T) Condition[T]
)

// Matches to true if any elements before it satisfies the given condition.
func LookBeforeAny[T any](cond Condition[T]) Condition[T] {
	return Lookaround(P(cond), -1)
}

// Matches to true if all elements before it satisfies the given condition.
func LookBeforeAll[T any](cond Condition[T]) Condition[T] {
	return Lookaround(P(cond), -1, WithAll(true))
}

// Matches to true if any element after it satisfies the given condition.
func LookAfterAny[T any](cond Condition[T]) Condition[T] {
	return Lookaround(P(cond), 1)
}

// Matches to true if all element after it satisfies the given condition.
func LookAfterAll[T any](cond Condition[T]) Condition[T] {
	return Lookaround(P(cond), 1, WithAll(true))
}

// Matches to true if elements around the current element is satisfies the given condition.
func Lookaround[T any](fn LookaroundCondFunc[T], interval int, options ...LookaroundOption) Condition[T] {
	if interval == 0 {
		panic(ErrInvalidInterval)
	}

	c := lookaroundCond[T]{
		fn:       fn,
		interval: interval,
	}

	for _, option := range options {
		option(&c.lookaroundConfig)
	}

	return c
}

// Condition function for lookaround at the current element.
func P[T any](cond Condition[T]) LookaroundCondFunc[T] {
	return func(x T) Condition[T] {
		return cond
	}
}

// The maximum distance from the current element. Zero (the default) means unlimited.
func WithMaxDist(maxDist int) LookaroundOption {
	return func(c *lookaroundConfig) {
		if maxDist < 0 {
			panic(ErrInvalidMaxDist)
		}

		if maxDist != 0 && c.startDist != 0 && maxDist < c.startDist {
			panic(ErrInvalidMaxOrStartDist)
		}

		c.maxDist = maxDist
	}
}

// The distance to start searching around the current element.
// Zero (the default) is treated as 1, the nearest neighbor.
func WithStartDist(startDist int) LookaroundOption {
	return func(c *lookaroundConfig) {
		if startDist < 0 {
			panic(ErrInvalidStartDist)
		}

		if startDist != 0 && c.maxDist != 0 && startDist > c.maxDist {
			panic(ErrInvalidMaxOrStartDist)
		}

		c.startDist = startDist
	}
}

// All elements around the current element must satisfy the condition.
func WithAll(all bool) LookaroundOption {
	return func(c *lookaroundConfig) {
		c.all = all
	}
}

func (c lookaroundCond[T]) Test(mctx MatchContext[T]) bool {
	low := 0
	cLow := mctx.CurrentIndex - c.maxDist
	if c.maxDist != 0 && cLow >= 0 {
		low = cLow
	}

	// Compare against the remaining distance, as adding a large
	// max distance to the current index may overflow (extreme edge case!)
	high := len(mctx.Values) - 1
	if c.maxDist != 0 && c.maxDist < high-mctx.CurrentIndex {
		high = mctx.CurrentIndex + c.maxDist
	}

	// Default the start to be:
	// - <current index> + 1 if interval is positive
	// - <current index> - 1 if interval is negative
	var start int
	if c.interval < 0 {
		if c.startDist != 0 {
			start = mctx.CurrentIndex - c.startDist
		} else {
			start = mctx.CurrentIndex - 1
		}
	} else if c.interval > 0 {
		if c.startDist != 0 {
			start = mctx.CurrentIndex + c.startDist
		} else {
			start = mctx.CurrentIndex + 1
		}
	}

	cond := c.fn(mctx.CurrentValue())

	if c.all {
		matched := false

		for j := start; j >= low && j <= high; j += c.interval {
			submctx := MatchContext[T]{
				Values:       mctx.Values,
				CurrentIndex: j,
			}

			if !cond.Test(submctx) {
				return false
			}

			matched = true
		}

		return matched
	}

	for j := start; j >= low && j <= high; j += c.interval {
		submctx := MatchContext[T]{
			Values:       mctx.Values,
			CurrentIndex: j,
		}

		if cond.Test(submctx) {
			return true
		}
	}

	return false
}
