package attribute

import "fmt"

type Role uint8

const Identifier Role = 1

type Value struct {
	Text string
	Role Role
}

func ID[T any](v T) KeyValue {
	return Attribute("ID", Value{Text: fmt.Sprint(v), Role: Identifier})
}

type KeyValue struct {
	Key   string
	Value Value
}

func Attribute(key string, value Value) KeyValue {
	return KeyValue{Key: key, Value: value}
}

func ValueOf[T any](v T) Value {
	return Value{Text: fmt.Sprint(v)}
}

func OptionalValue[T any](value *T) Value {
	if value == nil {
		return ValueOf("-")
	}
	return ValueOf(*value)
}

func OptionalStringValue(value *string) Value {
	if value == nil || *value == "" {
		return ValueOf("-")
	}
	return ValueOf(*value)
}

// Optional renders the provided pointer. Missing values are displayed as "-".
func Optional[T any](key string, value *T) KeyValue {
	return Attribute(key, OptionalValue(value))
}

// OptionalString renders string pointers, treating nil or empty values as "-".
func OptionalString(key string, value *string) KeyValue {
	return Attribute(key, OptionalStringValue(value))
}
