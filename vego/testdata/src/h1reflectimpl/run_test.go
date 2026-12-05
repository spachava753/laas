package h1reflectimpl

import "testing"

func TestH1ReflectImplSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected reflect.TypeFor[int]().Implements(evilIface{}) to run before table was initialised")
	}
}
