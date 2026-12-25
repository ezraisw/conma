package condition

import (
	"reflect"
	"strings"
)

type (
	checkCond struct {
		fn func(x interface{}) bool
	}
	fieldCheckCond struct {
		target []string
		fn     func(x interface{}) bool
	}

	CheckFunc func(x interface{}) bool
)

// Matches to true if an element satisfies the given check function for the specified value.
func Check(fn CheckFunc) Condition {
	return checkCond{
		fn: fn,
	}
}

func (c checkCond) Test(mctx MatchContext) bool {
	return c.fn(mctx.CurrentValue())
}

// Matches to true if a struct element's value satisfies the given check function for the specified value.
//
// The target is a dot-separated path through structs and maps with string keys.
// It never matches if the path cannot be followed or leads to an unexported field.
func FieldCheck(target string, fn CheckFunc) Condition {
	return fieldCheckCond{
		target: strings.Split(target, "."),
		fn:     fn,
	}
}

func (c fieldCheckCond) Test(mctx MatchContext) bool {
	rv := reflect.ValueOf(mctx.CurrentValue())

	for i := 0; i < len(c.target); i++ {
		// An interface may hold a pointer, so keep going until neither is left.
		for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
			rv = rv.Elem()
		}

		switch rv.Kind() {
		case reflect.Struct:
			rv = structField(rv, c.target[i])
		case reflect.Map:
			rv = mapValue(rv, c.target[i])
		default:
			return false
		}

		if !rv.IsValid() {
			return false
		}
	}

	// Values obtained from unexported fields cannot be read.
	if !rv.CanInterface() {
		return false
	}

	return c.fn(rv.Interface())
}

// Obtain a struct field by name, or the zero reflect.Value if it cannot be reached.
//
// Unlike reflect.Value.FieldByName, this does not panic if the field is
// promoted from a nil embedded pointer.
func structField(rv reflect.Value, name string) reflect.Value {
	field, ok := rv.Type().FieldByName(name)
	if !ok {
		return reflect.Value{}
	}

	for _, i := range field.Index {
		if rv.Kind() == reflect.Ptr {
			if rv.IsNil() {
				return reflect.Value{}
			}
			rv = rv.Elem()
		}
		rv = rv.Field(i)
	}

	return rv
}

// Obtain a map value by name, or the zero reflect.Value if there is none.
//
// Unlike reflect.Value.MapIndex, this does not panic if the map's key type
// cannot hold a string.
func mapValue(rv reflect.Value, name string) reflect.Value {
	key := reflect.ValueOf(name)
	keyType := rv.Type().Key()

	if !key.Type().AssignableTo(keyType) {
		if keyType.Kind() != reflect.String {
			return reflect.Value{}
		}
		key = key.Convert(keyType)
	}

	return rv.MapIndex(key)
}

// Shallow equality check with the given value.
func Eq(val interface{}) CheckFunc {
	return func(x interface{}) bool {
		return val == x
	}
}

// Deep (recursive) equality check with the given value.
func DeepEq(val interface{}) CheckFunc {
	return func(x interface{}) bool {
		return reflect.DeepEqual(val, x)
	}
}

// Length equality check of array, channel, map, slice, or string.
func Len(len int) CheckFunc {
	return func(x interface{}) bool {
		rv := reflect.ValueOf(x)

		switch rv.Kind() {
		case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice, reflect.String:
			return rv.Len() == len
		default:
			return false
		}
	}
}
