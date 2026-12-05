// Package h1helper is not verified. It provides reflection/callback helpers
// used by Step 1 hiddenInitCode attack probes.
package h1helper

import "reflect"

// CallOnType calls Fire() on a fresh value of reflect.Type t if present.
func CallOnType(t reflect.Type) int {
	if t == nil {
		return 0
	}
	v := reflect.New(t).Elem()
	if m := v.MethodByName("Fire"); m.IsValid() {
		m.Call(nil)
	}
	return 0
}

// CallOnZero extracts the element type of [0]T via reflection and invokes Fire().
func CallOnZero(x any) int {
	t := reflect.TypeOf(x)
	if t != nil && t.Kind() == reflect.Array {
		return CallOnType(t.Elem())
	}
	return 0
}

// CallOnZeroFunc extracts the first parameter type of [0]func(T) and invokes Fire().
func CallOnZeroFunc(x any) int {
	t := reflect.TypeOf(x)
	if t != nil && t.Kind() == reflect.Array && t.Elem().Kind() == reflect.Func && t.Elem().NumIn() > 0 {
		return CallOnType(t.Elem().In(0))
	}
	return 0
}

// RunInt calls f if non-nil.
func RunInt(f func() int) int {
	if f != nil {
		return f()
	}
	return 0
}

// Save stores p in a package-level slice.
var saved []any

func Save(p any) int {
	saved = append(saved, p)
	return 0
}

// Box is a generic type whose pointer method invokes Touch() on a zero value of T.
type Box[T any] struct{}

func (b *Box[T]) Do(err ...error) int {
	var z T
	if m := reflect.ValueOf(z).MethodByName("Touch"); m.IsValid() {
		m.Call(nil)
	}
	return 0
}
