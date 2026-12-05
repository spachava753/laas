// Package s2f17b guards F17 Repro 2: passing an unreliable or unchecked
// code-holding value to a verified function with NO Requires (safeCall) in an
// initialiser must be reported (via initSawUnreliable, aborted runInitialiser,
// and FuncLit-containing runInitialiser).
package s2f17b

// One claims to return 1.
//
// @Ensures r = 1
type One func() (r int)

// safeCall has no Requires, relies on One's contract, and returns f().
//
// @Ensures r >= 0
func safeCall(f One) (r int) {
	if f == nil {
		return 0
	}
	return f()
}

var BadFn One = func() int { return -1 }

func makeOne() One { return func() int { return -1 } }

var x = safeCall(BadFn) // want `^vego: safeCall is called in an initialiser after reading a variable whose initialiser does not verify, and takes a code-holding argument whose contract cannot be relied on$`

var y = safeCall(makeOne()) // want `^vego: safeCall is called in an initialiser whose verification stopped before this call, so a code-holding argument is not checked against its contract$`

var z = safeCall(func() int { return -1 }) // want `^vego: safeCall is called in an initialiser whose verification stopped before this call, so a code-holding argument is not checked against its contract$`
