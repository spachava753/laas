// Package everydaylib holds read-only globals and value-receiver types
// imported by package everyday to test cross-package value receivers.
package everydaylib

type Box struct {
	X int
}

// Get returns the value stored in the box.
//
// @Ensures r = b.X
func (b Box) Get() (r int) {
	return b.X
}

var ReadOnlyBox = Box{X: 7}

// @Ensures True
type Callback func()

// RunWith runs fn if non-nil, ignoring n.
func RunWith(n int, fn Callback) {
	if fn != nil {
		fn()
	}
}

var (
	GlobalCallbacks   = []Callback{}
	GlobalCallbackMap = map[int]Callback{}
)
