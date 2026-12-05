// Package s2f8 guards F8 of F45: widening readable to !dataType must not
// regress F1 (FuncLit calls and direct Requires violations in initialisers),
// and multi-result / FuncLit *log.Logger initialisers must record initWhy.
package s2f8

import "log"

// @Invariant n >= 0
var n = 0

// set updates n.
//
// @Requires k >= 0
// @Modifies n
// @Ensures n' = k
func set(k int) (r int) {
	n = k
	return k
}

// F8a: map of uncontracted funcs (now in readable) with a FuncLit calling
// set(-1) in the second entry — F1 must still report set(-1)!
var handlers = map[string]func(){
	"a": func() {},
	"b": func() {
		set(-1) // want `^vego: set is called in a function literal in the initialiser of a package-level variable, where its Requires is not checked`
	},
}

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

// F8b: direct call set(-1) in a code-holding struct initialiser must report F1
// at the declaration AND mark badHolder unreliable.
var badHolder = Holder{
	N:  set(-1), // want `^vego: precondition of set may not hold in an initialiser, where a verified function relies on it for what it writes: k >= 0$`
	Fn: posOne,
}

// ReadBadHolder reads badHolder, which must be refused.
//
// @Ensures True
func ReadBadHolder() (r int) {
	return badHolder.N // want `^vego: cannot verify ReadBadHolder: badHolder cannot be relied on: its initialiser calls a verified function outside its Requires$`
}

// F8c: multi-result and FuncLit *log.Logger initialisers must record initWhy.
func twoLoggers() (*log.Logger, int) {
	return log.New(nil, "", 0), 1
}

var multiLog, _ = twoLoggers()

var litLog = func() *log.Logger {
	return log.New(nil, "", 0)
}()

// ReadMultiLog must refuse multiLog.
//
// @Ensures True
func ReadMultiLog() (ok bool) {
	return multiLog != nil // want `^vego: cannot verify ReadMultiLog: multiLog cannot be relied on: its initialiser does not verify`
}

// ReadLitLog must refuse litLog.
//
// @Ensures True
func ReadLitLog() (ok bool) {
	return litLog != nil // want `^vego: cannot verify ReadLitLog: litLog cannot be relied on: its initialiser contains a function literal`
}
