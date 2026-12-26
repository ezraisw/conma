package condition_test

import (
	"testing"

	"github.com/ezraisw/conma/condition"
	"github.com/stretchr/testify/assert"
)

func TestAndPanicEmptyCond(t *testing.T) {
	assert.PanicsWithError(
		t,
		condition.ErrEmptyCond.Error(),
		func() {
			condition.And[int]()
		},
	)
}

func TestAnd(t *testing.T) {
	c := condition.And(
		condition.Check(func(num int) bool { return num > 350 }),
		condition.Check(func(num int) bool { return num < 400 }),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{0, 1, 8}),
	}

	testCond(t, c, test)
}

func TestOrPanicEmptyCond(t *testing.T) {
	assert.PanicsWithError(
		t,
		condition.ErrEmptyCond.Error(),
		func() {
			condition.Or[int]()
		},
	)
}

func TestOr(t *testing.T) {
	c := condition.Or(
		condition.Check(condition.Eq(dummyIntValues[0])),
		condition.Check(condition.Eq(dummyIntValues[1])),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{0, 1}),
	}

	testCond(t, c, test)
}

func TestNot(t *testing.T) {
	c := condition.Not(
		condition.Check(func(num int) bool { return num > 400 }),
	)

	test := CondTest[int]{
		Values:       dummyIntValues,
		Expectations: makeExpectations(len(dummyIntValues), []int{0, 1, 2, 4, 5, 6, 7, 8, 9}),
	}

	testCond(t, c, test)
}
