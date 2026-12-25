package condition_test

import (
	"testing"

	"github.com/ezraisw/conma/condition"
)

func TestCheckDeepEq(t *testing.T) {
	condVal := dummyStructValues[0]
	c := condition.Check(condition.DeepEq(condVal))

	values := []interface{}{
		dummyStructValues[0],
		dummyStructValues[1],
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestCheckEq(t *testing.T) {
	condVal := dummyStringValues[0]
	c := condition.Check(condition.Eq(condVal))

	values := []interface{}{
		dummyStringValues[0],
		dummyStringValues[1],
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestCheckLen(t *testing.T) {
	condLen := 3
	c := condition.Check(condition.Len(condLen))

	values := []interface{}{
		dummyStructValues,
		dummyStringValues,
		dummyIntValues,
		dummyRogueStructValue,
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}

func TestCheck(t *testing.T) {
	condFn := func(x interface{}) bool {
		str, ok := x.(string)
		if !ok {
			return false
		}

		return len(str) > 15
	}
	c := condition.Check(condFn)

	values := []interface{}{
		dummyStringValues[0],
		dummyStringValues[1],
		dummyIntValues[0],
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{1}),
	}

	testCond(t, c, test)
}

func TestFieldCheckEq(t *testing.T) {
	condTarget := "Field1.Field2"
	condVal := dummyStructValues[0].Field1.Field2

	c := condition.FieldCheck(condTarget, condition.Eq(condVal))

	values := []interface{}{
		dummyStructValues[0],
		dummyStructValues[1],
		dummyStructValues[2],
		dummyMapValue,
		dummyRogueStructValue,
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 3}),
	}

	testCond(t, c, test)
}

func TestFieldCheck(t *testing.T) {
	condTarget := "Field1.Field3"
	condFn := func(x interface{}) bool {
		num, ok := x.(int)
		if !ok {
			return false
		}

		return num < 60
	}

	c := condition.FieldCheck(condTarget, condFn)

	values := []interface{}{
		dummyStructValues[0],
		dummyStructValues[1],
		dummyStructValues[2],
		dummyRogueStructValue,
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{1}),
	}

	testCond(t, c, test)
}

func TestFieldCheckPointerInInterface(t *testing.T) {
	sub := &exampleSubSubStruct{Field1: "match"}
	var nilSub *exampleSubSubStruct

	c := condition.FieldCheck("Field3.Field1", condition.Eq("match"))

	values := []interface{}{
		exampleSubStruct1{Field3: sub},
		map[string]interface{}{"Field3": sub},
		map[string]interface{}{"Field3": &sub},
		map[string]interface{}{"Field3": nilSub},
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0, 1, 2}),
	}

	testCond(t, c, test)
}

func TestFieldCheckUnexportedField(t *testing.T) {
	type hidden struct {
		field string
	}

	c := condition.FieldCheck("field", condition.Eq("match"))

	values := []interface{}{
		hidden{field: "match"},
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{}),
	}

	testCond(t, c, test)
}

func TestFieldCheckMapKeyTypes(t *testing.T) {
	type key string

	c := condition.FieldCheck("name", condition.Eq("match"))

	values := []interface{}{
		map[string]string{"name": "match"},
		map[key]string{"name": "match"},
		map[interface{}]string{"name": "match"},
		map[int]string{1: "match"},
	}

	test := CondTest{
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

	c := condition.FieldCheck("Name", condition.Eq("match"))

	values := []interface{}{
		embedder{Embedded: &Embedded{Name: "match"}},
		embedder{Embedded: nil},
	}

	test := CondTest{
		Values:       values,
		Expectations: makeExpectations(len(values), []int{0}),
	}

	testCond(t, c, test)
}
