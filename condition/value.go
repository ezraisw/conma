package condition

import (
	"reflect"
	"strings"
)

type (
	checkCond[T any] struct {
		fn CheckFunc[T]
	}
	fieldCheckCond[T, F any] struct {
		target []string
		fn     CheckFunc[F]
	}

	CheckFunc[T any] func(x T) bool
)

// Matches to true if an element satisfies the given check function for the specified value.
func Check[T any](fn CheckFunc[T]) Condition[T] {
	return checkCond[T]{
		fn: fn,
	}
}

func (c checkCond[T]) Test(mctx MatchContext[T]) bool {
	return c.fn(mctx.CurrentValue())
}

// Matches to true if the value obtained from an element satisfies the given check function.
//
// Prefer this over FieldCheck when the element type is known, as the compiler
// can then verify the field and its type. Unlike FieldCheck, which does not
// match in that case, the getter has to handle nil pointers itself.
func Field[T, F any](get func(x T) F, fn CheckFunc[F]) Condition[T] {
	return Check(func(x T) bool {
		return fn(get(x))
	})
}

// Matches to true if a struct element's value satisfies the given check function for the specified value.
//
// The target is a dot-separated path through structs and maps with string keys.
// It never matches if the path cannot be followed, leads to an unexported field,
// or leads to a value that is not of the type accepted by the check function.
func FieldCheck[T, F any](target string, fn CheckFunc[F]) Condition[T] {
	return fieldCheckCond[T, F]{
		target: strings.Split(target, "."),
		fn:     fn,
	}
}

func (c fieldCheckCond[T, F]) Test(mctx MatchContext[T]) bool {
	// Go through a pointer, as passing the element itself would copy it to the heap.
	rv := reflect.ValueOf(&mctx.Values[mctx.CurrentIndex]).Elem()

	for i := 0; i < len(c.target); i++ {
		// An interface may hold a pointer, so keep going until neither is left.
		for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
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

	raw := rv.Interface()
	val, ok := raw.(F)

	// Asserting a nil interface always fails, although nil is a valid value
	// when F is an interface type. In that case val is nil as well.
	if !ok && (raw != nil || any(val) != nil) {
		return false
	}

	return c.fn(val)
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
		if rv.Kind() == reflect.Pointer {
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
//
// If T is or contains an interface type, this can panic when both interfaces
// hold the same type and that type cannot be compared, such as a slice or a map.
func Eq[T comparable](val T) CheckFunc[T] {
	return func(x T) bool {
		return val == x
	}
}

// Deep (recursive) equality check with the given value.
func DeepEq[T any](val T) CheckFunc[T] {
	return func(x T) bool {
		return reflect.DeepEqual(val, x)
	}
}

// Length equality check of array, channel, map, slice, or string.
func Len[T any](len int) CheckFunc[T] {
	return func(x T) bool {
		rv := reflect.ValueOf(x)

		switch rv.Kind() {
		case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice, reflect.String:
			return rv.Len() == len
		default:
			return false
		}
	}
}
