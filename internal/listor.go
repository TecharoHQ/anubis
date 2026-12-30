package internal

// ListOr[T any] is a slice that can contain either a single T or multiple T values.
// During JSON unmarshaling, it checks if the first character is '[' to determine
// whether to treat the JSON as an array or a single value.
type ListOr[T any] []T

func (lo *ListOr[T]) UnmarshalYAML(unmarshal func(any) error) error {
	if err := unmarshal((*[]T)(lo)); err == nil {
		return nil
	}

	var single T
	if err := unmarshal(&single); err != nil {
		return nil
	}
	*lo = ListOr[T]{single}
	return nil
}
