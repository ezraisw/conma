package condition

type MatchContext[T any] struct {
	// The array of values to be matched with.
	Values []T

	// The current index of the value to be matched.
	CurrentIndex int
}

// Obtain the current value derived from the current index.
func (c MatchContext[T]) CurrentValue() T {
	return c.Values[c.CurrentIndex]
}
