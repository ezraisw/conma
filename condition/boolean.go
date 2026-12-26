package condition

type (
	orCond[T any]  []Condition[T]
	andCond[T any] []Condition[T]
	notCond[T any] struct {
		cond Condition[T]
	}
)

// Matches to true if any of the subconditions matches to true.
func Or[T any](conds ...Condition[T]) Condition[T] {
	if len(conds) == 0 {
		panic(ErrEmptyCond)
	}

	return orCond[T](conds)
}

func (c orCond[T]) Test(mctx MatchContext[T]) bool {
	for _, cond := range c {
		if cond.Test(mctx) {
			return true
		}
	}

	return false
}

// Matches to true if all of the subconditions matches to true.
func And[T any](conds ...Condition[T]) Condition[T] {
	if len(conds) == 0 {
		panic(ErrEmptyCond)
	}

	return andCond[T](conds)
}

func (c andCond[T]) Test(mctx MatchContext[T]) bool {
	for _, cond := range c {
		if !cond.Test(mctx) {
			return false
		}
	}

	return true
}

// Negates the subcondition's matching result.
func Not[T any](cond Condition[T]) Condition[T] {
	return notCond[T]{cond: cond}
}

func (c notCond[T]) Test(mctx MatchContext[T]) bool {
	return !c.cond.Test(mctx)
}
