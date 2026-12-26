package condition

type Condition[T any] interface {
	// Test a condition for an element at a given the match context.
	Test(mctx MatchContext[T]) bool
}
