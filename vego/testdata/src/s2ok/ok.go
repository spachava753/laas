// Package s2ok tests ordinary verified programs enabled by F45 Step 2:
// [0]func() structs (jsontext.Token-style), fixed/assigned/boxed code-holding
// globals, Q1 logger fallback, and F9 holdsModifiable — two of each, in both
// orders.
package s2ok

import (
	"io"
	"log"
)

type discard struct{}

// Write discards p.
//
// @Ensures n = |p| And err = nil
func (discard) Write(p []byte) (n int, err error) { return len(p), nil }

// Token mimics encoding/json/jsontext.Token with a non-comparable [0]func().
type Token struct {
	_    [0]func()
	Kind byte
	Num  int
}

var (
	tokA     = Token{Kind: 'a', Num: 10}
	tokB     = Token{Kind: 'b', Num: 20}
	tokTable = []Token{{Kind: 'a', Num: 10}, {Kind: 'b', Num: 20}}
)

// ReadTokensAB reads both fixed tokens and tokTable in A-then-B order.
//
// @Ensures r = 30
func ReadTokensAB() (r int) {
	return tokA.Num + tokTable[1].Num
}

// ReadTokensBA reads both fixed tokens and tokTable in B-then-A order.
//
// @Ensures r = 30
func ReadTokensBA() (r int) {
	return tokB.Num + tokTable[0].Num
}

// Pos returns a positive number.
//
// @Ensures r > 0
type Pos func() (r int)

// @Ensures r = 1
func posOne() (r int) { return 1 }

// @Ensures r = 2
func posTwo() (r int) { return 2 }

// Config holds both data and code (a contracted function and an io.Writer).
type Config struct {
	N  int
	Fn Pos
	W  io.Writer
}

// @Requires fn != nil
// @Ensures c.N = n And c.Fn != nil
func makeConfig(n int, fn Pos) (c Config) {
	return Config{N: n, Fn: fn, W: discard{}}
}

// Fixed code-holding structs (direct literal and verified helper with initFacts).
var (
	cfgA = Config{N: 1, Fn: posOne, W: discard{}}
	cfgB = makeConfig(2, posTwo)
)

// UseConfigsAB reads and calls cfgA then cfgB.
//
// @Ensures r > 0
func UseConfigsAB(_ int) (r int) {
	a := cfgA.N
	if cfgA.Fn != nil {
		a = cfgA.Fn()
	}
	b := cfgB.N
	if cfgB.Fn != nil {
		b = cfgB.Fn()
	}
	if a < 1000 && b < 1000 {
		return a + b
	}
	return 1
}

// UseConfigsBA reads and calls cfgB then cfgA.
//
// @Ensures r > 0
func UseConfigsBA(_ int) (r int) {
	b := cfgB.N
	if cfgB.Fn != nil {
		b = cfgB.Fn()
	}
	a := cfgA.N
	if cfgA.Fn != nil {
		a = cfgA.Fn()
	}
	if a < 1000 && b < 1000 {
		return b + a
	}
	return 1
}

// Kind-2 assigned code-holding structs (two of them).
var (
	dynA = Config{N: 10, Fn: posOne, W: discard{}}
	dynB = Config{N: 20, Fn: posTwo, W: discard{}}
)

// SetDynAB updates dynA then dynB.
//
// @Modifies dynA, dynB
// @Ensures dynA.N' = 11 And dynB.N' = 22
func SetDynAB() {
	dynA = Config{N: 11, Fn: posOne, W: discard{}}
	dynB = Config{N: 22, Fn: posTwo, W: discard{}}
}

// SetDynBA updates dynB then dynA.
//
// @Modifies dynA, dynB
// @Ensures dynB.N' = 22 And dynA.N' = 11
func SetDynBA() {
	dynB = Config{N: 22, Fn: posTwo, W: discard{}}
	dynA = Config{N: 11, Fn: posOne, W: discard{}}
}

// CallDynAB calls dynA.Fn then dynB.Fn.
//
// @Ensures r > 0
func CallDynAB(_ int) (r int) {
	if dynA.Fn != nil {
		return dynA.Fn()
	}
	if dynB.Fn != nil {
		return dynB.Fn()
	}
	return 1
}

// CallDynBA calls dynB.Fn then dynA.Fn.
//
// @Ensures r > 0
func CallDynBA(_ int) (r int) {
	if dynB.Fn != nil {
		return dynB.Fn()
	}
	if dynA.Fn != nil {
		return dynA.Fn()
	}
	return 1
}

// Kind-3 boxed code-holding structs and boxed function values (two of each).
var (
	boxA   = Config{N: 3, Fn: posOne, W: discard{}}
	boxB   = Config{N: 4, Fn: posTwo, W: discard{}}
	boxFnA = Pos(posOne)
	boxFnB = Pos(posTwo)
)

// UseBoxAB takes addresses of boxA/boxB and boxFnA/boxFnB in A-then-B order.
//
// @Modifies boxA, boxB, boxFnA, boxFnB
// @Ensures r > 0
func UseBoxAB(_ int) (r int) {
	pa := &boxA
	pb := &boxB
	fa := &boxFnA
	fb := &boxFnB
	pa.N = 5
	pb.N = 6
	*fa = posOne
	*fb = posTwo
	if pa.Fn != nil {
		return pa.Fn()
	}
	if *fb != nil {
		return (*fb)()
	}
	return 1
}

// UseBoxBA operates on boxB/boxA and boxFnB/boxFnA in B-then-A order.
//
// @Modifies boxA, boxB, boxFnA, boxFnB
// @Ensures r > 0
func UseBoxBA(_ int) (r int) {
	pb := &boxB
	pa := &boxA
	fb := &boxFnB
	fa := &boxFnA
	pb.N = 7
	pa.N = 8
	*fb = posTwo
	*fa = posOne
	if pb.Fn != nil {
		return pb.Fn()
	}
	if *fa != nil {
		return (*fa)()
	}
	return 1
}

// Q1 logger fallback: exported and renamed loggers are readable as ordinary
// fixed *log.Logger globals (no ready assumption / no inert dropping).
var (
	ExportedLog = log.New(discard{}, "", 0)
	renamedLog  = log.New(discard{}, "", 0)
)

func renameIt() { renamedLog.SetPrefix("p: ") }

// CheckLoggers reads both fallback loggers without calling Print.
//
// @Ensures True
func CheckLoggers() (ok bool) {
	return ExportedLog != nil && renamedLog != nil
}

// PrintWithReady calls Print on a fallback logger when ready and Modifies are explicit.
//
// @Requires ready(renamedLog)
// @Modifies renamedLog
// @Ensures True
func PrintWithReady() {
	if renamedLog != nil {
		renamedLog.Print("ok")
	}
}
