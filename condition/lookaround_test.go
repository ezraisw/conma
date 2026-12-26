package condition_test

import (
	"testing"

	"github.com/ezraisw/conma/condition"
	"github.com/stretchr/testify/assert"
)

func TestLookBeforeAny(t *testing.T) {
	c := condition.LookBeforeAny(
		condition.Check(condition.Eq(dummyIntValues[4])),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{5, 6, 7, 8, 9}),
	}

	testCond(t, c, test)
}

func TestLookBeforeAll(t *testing.T) {
	c := condition.LookBeforeAll(
		condition.Check(func(num int) bool { return num > 300 }),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{1, 2}),
	}

	testCond(t, c, test)
}

func TestLookAfterAny(t *testing.T) {
	c := condition.LookAfterAny(
		condition.Check(condition.Eq(dummyIntValues[5])),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{0, 1, 2, 3, 4}),
	}

	testCond(t, c, test)
}

func TestLookAfterAll(t *testing.T) {
	c := condition.LookAfterAll(
		condition.Check(func(num int) bool { return num > 200 }),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{7, 8}),
	}

	testCond(t, c, test)
}

func TestLookaroundDependsOnCurrentElement(t *testing.T) {
	values := []int{1, 1, 2, 2, 1}

	// Matches an element that is equal to the one right before it.
	c := condition.Lookaround(
		func(x int) condition.Condition[int] {
			return condition.Check(condition.Eq(x))
		},
		-1,
		condition.WithMaxDist(1),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{1, 3}),
	}

	testCond(t, c, test)
}

func TestLookaroundPositiveIntervalSkipsElements(t *testing.T) {
	values := []int{0, 0, 1, 0, 0, 1}

	c := condition.Lookaround(condition.P(condition.Check(condition.Eq(1))), 2)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1, 2, 4}),
	}

	testCond(t, c, test)
}

func TestLookaroundNegativeIntervalSkipsElements(t *testing.T) {
	values := []int{0, 0, 1, 0, 0, 1}

	c := condition.Lookaround(condition.P(condition.Check(condition.Eq(1))), -2)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{3, 5}),
	}

	testCond(t, c, test)
}

func TestLookaroundWithAllFalse(t *testing.T) {
	values := []int{1, 2, 3}

	c := condition.Lookaround(
		condition.P(condition.Check(condition.Eq(3))),
		1,
		condition.WithAll(false),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1}),
	}

	testCond(t, c, test)
}

func TestLookaroundZeroMaxDistIsUnlimited(t *testing.T) {
	values := []int{1, 2, 3, 4, 5}

	c := condition.Lookaround(
		condition.P(condition.Check(condition.Eq(5))),
		1,
		condition.WithMaxDist(0),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1, 2, 3}),
	}

	testCond(t, c, test)
}

func TestLookaroundZeroMaxDistWithStartDist(t *testing.T) {
	values := []int{1, 2, 3, 4, 5}

	c := condition.Lookaround(
		condition.P(condition.Check(condition.Eq(5))),
		1,
		condition.WithStartDist(2),
		condition.WithMaxDist(0),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1, 2}),
	}

	testCond(t, c, test)
}

func TestLookaroundEqualMaxDistAndStartDist(t *testing.T) {
	values := []int{1, 2, 3, 4, 5}

	// Only the element at a distance of exactly 2 is looked at.
	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{2}),
	}

	testCond(t, condition.Lookaround(
		condition.P(condition.Check(condition.Eq(5))),
		1,
		condition.WithMaxDist(2),
		condition.WithStartDist(2),
	), test)

	testCond(t, condition.Lookaround(
		condition.P(condition.Check(condition.Eq(5))),
		1,
		condition.WithStartDist(2),
		condition.WithMaxDist(2),
	), test)
}

func TestLookaroundMaxDistDoesNotOverflow(t *testing.T) {
	const maxInt = int(^uint(0) >> 1)

	values := []int{1, 2, 3}

	c := condition.Lookaround(
		condition.P(condition.Check(condition.Eq(3))),
		1,
		condition.WithMaxDist(maxInt),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1}),
	}

	testCond(t, c, test)
}

func TestLookaroundPanicInvalidInterval(t *testing.T) {
	assert.PanicsWithError(
		t,
		condition.ErrInvalidInterval.Error(),
		func() {
			condition.Lookaround(condition.P(condition.Check(condition.Eq(0))), 0)
		},
	)
}

func TestLookaroundPanicInvalidMaxDist(t *testing.T) {
	assert.PanicsWithError(
		t,
		condition.ErrInvalidMaxDist.Error(),
		func() {
			condition.Lookaround(
				condition.P(condition.Check(condition.Eq(0))),
				1,
				condition.WithMaxDist(-10),
			)
		},
	)
}

func TestLookaroundPanicInvalidStartDist(t *testing.T) {
	assert.PanicsWithError(
		t,
		condition.ErrInvalidStartDist.Error(),
		func() {
			condition.Lookaround(
				condition.P(condition.Check(condition.Eq(0))),
				1,
				condition.WithStartDist(-10),
			)
		},
	)
}

func TestLookaroundPanicInvalidMaxOrStartDist(t *testing.T) {
	assert.PanicsWithError(
		t,
		condition.ErrInvalidMaxOrStartDist.Error(),
		func() {
			condition.Lookaround(
				condition.P(condition.Check(condition.Eq(0))),
				1,
				condition.WithMaxDist(5),
				condition.WithStartDist(10),
			)
		},
	)

	assert.PanicsWithError(
		t,
		condition.ErrInvalidMaxOrStartDist.Error(),
		func() {
			condition.Lookaround(
				condition.P(condition.Check(condition.Eq(0))),
				1,
				condition.WithStartDist(10),
				condition.WithMaxDist(5),
			)
		},
	)
}

func TestLookaroundNegativeIntervalWithMaxDist(t *testing.T) {
	values := []int{
		1000,
		300,
		70,
		70,
		300,
		70,
		300,
		300,
		70,
	}

	c := condition.And(
		condition.Check(condition.Eq(70)),
		condition.Lookaround(
			condition.P(
				condition.Check(func(num int) bool { return num < 200 }),
			),
			-1,
			condition.WithMaxDist(2),
		),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{3, 5}),
	}

	testCond(t, c, test)
}

func TestLookaroundNegativeIntervalWithStartDist(t *testing.T) {
	values := []int{
		1000,
		300,
		70,
		70,
		300,
		70,
		300,
		300,
		70,
	}

	c := condition.And(
		condition.Check(condition.Eq(70)),
		condition.Lookaround(
			condition.P(
				condition.Check(func(num int) bool { return num < 200 }),
			),
			-1,
			condition.WithStartDist(3),
		),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{5, 8}),
	}

	testCond(t, c, test)
}

func TestLookaroundNegativeIntervalWithMaxDistStartDistAndAll(t *testing.T) {
	values := []int{
		70,
		1000,
		300,
		70,
		70,
		300,
		300,
		70,
		70,
		300,
		1000,
	}

	c := condition.And(
		condition.Check(condition.Eq(300)),
		condition.Lookaround(
			condition.P(condition.Check(condition.Eq(70))),
			-1,
			condition.WithMaxDist(3),
			condition.WithStartDist(2),
			condition.WithAll(true),
		),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{2, 6}),
	}

	testCond(t, c, test)
}

func TestLookaroundPositiveIntervalWithMaxDist(t *testing.T) {
	values := []int{
		70,
		300,
		300,
		70,
		300,
		70,
		70,
		300,
		1000,
		50,
	}

	c := condition.And(
		condition.Check(condition.Eq(70)),
		condition.Lookaround(
			condition.P(
				condition.Check(func(num int) bool { return num < 200 }),
			),
			1,
			condition.WithMaxDist(2),
		),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{3, 5}),
	}

	testCond(t, c, test)
}

func TestLookaroundPositiveIntervalWithStartDist(t *testing.T) {
	values := []int{
		70,
		300,
		300,
		70,
		300,
		70,
		70,
		300,
		1000,
	}

	c := condition.And(
		condition.Check(condition.Eq(70)),
		condition.Lookaround(
			condition.P(
				condition.Check(func(num int) bool { return num < 200 }),
			),
			1,
			condition.WithStartDist(3),
		),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 3}),
	}

	testCond(t, c, test)
}

func TestLookaroundPositiveIntervalWithMaxDistStartDistAndAll(t *testing.T) {
	values := []int{
		70,
		70,
		300,
		300,
		70,
		70,
		300,
		1000,
	}

	c := condition.And(
		condition.Check(condition.Eq(70)),
		condition.Lookaround(
			condition.P(condition.Check(condition.Eq(300))),
			1,
			condition.WithMaxDist(3),
			condition.WithStartDist(2),
			condition.WithAll(true),
		),
	)

	test := CondTest[int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}
