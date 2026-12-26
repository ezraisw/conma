package condition_test

import (
	"errors"
	"testing"

	"github.com/ezraisw/conma/condition"
)

func TestCheckDeepEq(t *testing.T) {
	c := condition.Check(condition.DeepEq(dummyStructValues[0]))

	test := CondTest[exampleStruct]{
		Values:       dummyStructValues,
		Expectations: makeExpectations(len(dummyStructValues), []int{0}),
	}

	testCond(t, c, test)
}

func TestCheckDeepEqUncomparable(t *testing.T) {
	c := condition.Check(condition.DeepEq([]int{1, 2}))

	values := [][]int{
		{1, 2},
		{1, 3},
	}

	test := CondTest[[]int]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestCheckEq(t *testing.T) {
	c := condition.Check(condition.Eq(dummyStringValues[0]))

	test := CondTest[string]{
		Values:       dummyStringValues,
		Expectations: makeExpectations(len(dummyStringValues), []int{0}),
	}

	testCond(t, c, test)
}

func TestCheckLen(t *testing.T) {
	c := condition.Check(condition.Len[any](3))

	values := []any{
		dummyStructValues,
		dummyStringValues,
		dummyIntValues,
		dummyRogueStructValue,
		"abc",
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 4}),
	}

	testCond(t, c, test)
}

func TestCheckLenOtherKinds(t *testing.T) {
	c := condition.Check(condition.Len[any](2))

	// The length of a channel is the number of queued elements, not its capacity.
	queued := make(chan int, 3)
	queued <- 1
	queued <- 2

	values := []any{
		[2]int{},
		[3]int{},
		map[string]int{"a": 1, "b": 2},
		map[string]int{"a": 1},
		queued,
		make(chan int, 2),
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 2, 4}),
	}

	testCond(t, c, test)
}

func TestCheck(t *testing.T) {
	c := condition.Check(func(str string) bool { return len(str) > 15 })

	test := CondTest[string]{
		Values:       dummyStringValues,
		Expectations: makeExpectations(len(dummyStringValues), []int{1}),
	}

	testCond(t, c, test)
}

func TestField(t *testing.T) {
	c := condition.Field(
		func(x exampleSubStruct2) string { return x.Field1.Field2 },
		condition.Eq("match"),
	)

	values := []exampleSubStruct2{
		{Field1: exampleSubSubStruct{Field2: "match"}},
		{Field1: exampleSubSubStruct{Field1: "match"}},
		{Field2: "match"},
	}

	test := CondTest[exampleSubStruct2]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestFieldCheckEq(t *testing.T) {
	c := condition.FieldCheck[any](
		"Field1.Field2",
		condition.Eq(dummyStructValues[0].Field1.Field2),
	)

	values := []any{
		dummyStructValues[0],
		dummyStructValues[1],
		dummyStructValues[2],
		dummyMapValue,
		dummyRogueStructValue,
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 3}),
	}

	testCond(t, c, test)
}

func TestFieldCheck(t *testing.T) {
	c := condition.FieldCheck[exampleStruct](
		"Field1.Field3",
		func(num int) bool { return num < 60 },
	)

	test := CondTest[exampleStruct]{
		Values:       dummyStructValues,
		Expectations: makeExpectations(len(dummyStructValues), []int{1}),
	}

	testCond(t, c, test)
}

func TestFieldCheckTypeMismatch(t *testing.T) {
	c := condition.FieldCheck[any](
		"name",
		func(str string) bool { return true },
	)

	values := []any{
		map[string]any{"name": "text"},
		map[string]any{"name": 1},
		map[string]any{"name": nil},
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestFieldCheckNilInterface(t *testing.T) {
	c := condition.FieldCheck[exampleSubStruct1]("Field3", condition.Eq[any](nil))

	values := []exampleSubStruct1{
		{Field3: nil},
		{Field3: 50},
	}

	test := CondTest[exampleSubStruct1]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestFieldCheckNonEmptyInterface(t *testing.T) {
	c := condition.FieldCheck[any](
		"err",
		func(err error) bool { return err == nil },
	)

	values := []any{
		map[string]any{"err": nil},
		map[string]any{"err": 5}, // Not an error, so it must not be passed as nil.
		map[string]any{"err": errors.New("failure")},
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestFieldCheckNilPointer(t *testing.T) {
	c := condition.FieldCheck[exampleStruct]("Field1", condition.Eq[*exampleSubStruct1](nil))

	test := CondTest[exampleStruct]{
		Values:       dummyStructValues,
		Expectations: makeExpectations(len(dummyStructValues), []int{2}),
	}

	testCond(t, c, test)
}

func TestFieldCheckPointerInInterface(t *testing.T) {
	sub := &exampleSubSubStruct{Field1: "match"}
	var nilSub *exampleSubSubStruct

	c := condition.FieldCheck[any]("Field3.Field1", condition.Eq("match"))

	values := []any{
		exampleSubStruct1{Field3: sub},
		map[string]any{"Field3": sub},
		map[string]any{"Field3": &sub},
		map[string]any{"Field3": nilSub},
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1, 2}),
	}

	testCond(t, c, test)
}

func TestFieldCheckUnexportedField(t *testing.T) {
	type hidden struct {
		field string
	}

	c := condition.FieldCheck[hidden]("field", condition.Eq("match"))

	values := []hidden{
		{field: "match"},
	}

	test := CondTest[hidden]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{}),
	}

	testCond(t, c, test)
}

func TestFieldCheckMapKeyTypes(t *testing.T) {
	type key string

	c := condition.FieldCheck[any]("name", condition.Eq("match"))

	values := []any{
		map[string]string{"name": "match"},
		map[key]string{"name": "match"},
		map[any]string{"name": "match"},
		map[int]string{1: "match"},
	}

	test := CondTest[any]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1, 2}),
	}

	testCond(t, c, test)
}

func TestFieldCheckEmbeddedPointer(t *testing.T) {
	type Embedded struct {
		Name string
	}
	type embedder struct {
		*Embedded
	}

	c := condition.FieldCheck[embedder]("Name", condition.Eq("match"))

	values := []embedder{
		{Embedded: &Embedded{Name: "match"}},
		{Embedded: nil},
	}

	test := CondTest[embedder]{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}
