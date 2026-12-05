// Package h1reflectimpl guards F15 Route B: reflect.TypeFor[int]().Implements(u)
// calls u.Kind() on its argument u, so an embedded reflect.Type argument can
// run package code during init even with a genuine receiver.
package h1reflectimpl

import (
	"io"
	"reflect"
)

var sawEarly bool

type evilIface struct{ reflect.Type }

func (evilIface) Kind() reflect.Kind {
	if len(table) < 3 {
		sawEarly = true
	}
	return reflect.Interface
}

var _ = reflect.TypeFor[int]().Implements(evilIface{reflect.TypeFor[io.Reader]()})

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: a function value or an interface method is called`
}
