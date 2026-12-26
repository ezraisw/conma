package mapping

type MapperFunc[T, R any] func(x T) R

// Create a mapper that directly returns the specified value.
// Essentially, this mapper does not care about the matched element.
func Value[T, R any](val R) MapperFunc[T, R] {
	return func(x T) R {
		return val
	}
}
