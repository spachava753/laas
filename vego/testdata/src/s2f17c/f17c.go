// Package s2f17c guards F17 Repro 3: when runInitialiser or
// checkValueInitialisers aborts early on an unsupported expression
// (unverified call or channel receive), outer unchecked calls to verified
// functions with Requires must still be reported.
package s2f17c

// @Invariant n >= 0
var n int

// requirePos stores k into n.
//
// @Requires k > 0
// @Modifies n
// @Ensures n' = k
func requirePos(k int) (r int) {
	n = k
	return k
}

func negFromChan() int {
	c := make(chan int, 1)
	c <- -1
	return <-c
}

func makeReadyChan() chan int {
	c := make(chan int, 1)
	c <- -1
	return c
}

var x = requirePos(negFromChan()) // want `^vego: requirePos is called in an initialiser whose verification stopped before this call, so its Requires is not checked$`

var y = requirePos(<-makeReadyChan()) // want `^vego: requirePos is called in an initialiser whose verification stopped before this call, so its Requires is not checked$`

// Pos returns a positive number.
//
// @Ensures r > 0
type Pos func() (r int)

// @Ensures r = 1
func posOne() (r int) { return 1 }

type Holder struct {
	N  int
	Fn Pos
}

// Same aborted-initialiser check inside checkValueInitialisers (code-holding var).
var h = Holder{
	N:  requirePos(negFromChan()), // want `^vego: requirePos is called in an initialiser whose verification stopped before this call, so its Requires is not checked$`
	Fn: posOne,
}

// ReadN reads n.
//
// @Ensures r >= 0
func ReadN() (r int) { return n }
