package conma_test

import (
	"testing"

	"github.com/ezraisw/conma"
	"github.com/ezraisw/conma/condition"
	"github.com/ezraisw/conma/mapping"
	"github.com/stretchr/testify/assert"
)

type exampleStruct struct {
	Name    string
	Code    int
	Message string
}

func exampleName(x exampleStruct) string    { return x.Name }
func exampleMessage(x exampleStruct) string { return x.Message }

func TestMap(t *testing.T) {
	slice := []exampleStruct{
		{
			Name:    "john",
			Code:    500,
			Message: "Example 1",
		},
		{
			Name:    "sebastian",
			Code:    700,
			Message: "Example 2",
		},
		{
			Name:    "<placeholder>",
			Code:    0,
			Message: "This is a placeholder for the next fields",
		},
		{
			Name:    "john",
			Code:    500,
			Message: "Example 3",
		},
	}

	expectedMapped := []string{
		"Doe",
		"Winters",
		"Example 3",
	}

	m := conma.NewWithEntries([]conma.Entry[exampleStruct, string]{
		{
			Cond: condition.And(
				condition.Not(condition.Field(exampleMessage, condition.Eq("Example 3"))),
				condition.Field(exampleName, condition.Eq("john")),
			),
			Mapper: mapping.Value[exampleStruct]("Doe"),
		},
		{
			Cond:   condition.Field(exampleMessage, condition.Eq("Example 2")),
			Mapper: mapping.Value[exampleStruct]("Winters"),
		},
		{
			Cond: condition.And(
				condition.Field(exampleName, condition.Eq("john")),
				condition.LookBeforeAny(
					condition.Field(exampleName, condition.Eq("<placeholder>")),
				),
			),
			Mapper: exampleMessage,
		},
	})

	mapped := m.MapSlice(slice)
	assert.Equal(t, expectedMapped, mapped)
}

func TestMapMixedTypes(t *testing.T) {
	m := conma.New[any, any]()
	m.Set(
		condition.FieldCheck[any]("Name", condition.Eq("john")),
		mapping.Value[any, any]("Doe"),
	)
	m.Set(
		condition.Check(condition.Eq[any](1)),
		mapping.Value[any, any](2),
	)

	mapped := m.MapSlice([]any{
		exampleStruct{Name: "john"},
		map[string]string{"Name": "john"},
		1,
		"1",
	})
	assert.Equal(t, []any{"Doe", "Doe", 2}, mapped)
}

func TestMapSliceNoMatch(t *testing.T) {
	m := conma.New[int, string]()

	mapped := m.MapSlice([]int{1, 2})
	assert.Equal(t, []string{}, mapped)
}

func TestNewWithEntriesDoesNotShareEntries(t *testing.T) {
	always := condition.Check(func(x int) bool { return true })

	// Spare capacity lets an append write into the shared backing array.
	entries := make([]conma.Entry[int, string], 0, 2)
	entries = append(entries, conma.Entry[int, string]{Cond: always, Mapper: mapping.Value[int]("base")})

	a := conma.NewWithEntries(entries)
	b := conma.NewWithEntries(entries)
	a.Set(always, mapping.Value[int]("a"))
	b.Set(always, mapping.Value[int]("b"))

	values := []int{1}
	assert.Equal(t, []string{"base", "a"}, a.MapSlice(values))
	assert.Equal(t, []string{"base", "b"}, b.MapSlice(values))
}
