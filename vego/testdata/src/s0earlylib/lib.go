// Package s0earlylib has hidden init code AND exports variables of contracted
// function and interface types, testing F2 of F45 S0.
package s0earlylib

import "io"

// Pos returns a positive number.
//
// @Ensures r > 0
type Pos func() (r int)

// one returns 1.
//
// @Ensures r > 0
func one() (r int) { return 1 }

// hidden triggers hiddenInitCode without spawning a goroutine at runtime.
var _ = func() int {
	if false {
		go func() {}()
	}
	return 0
}()

// Good and Good2 have verified initialisers.
var Good Pos = func() (r int) { return 1 }

var Good2 Pos = one

// Bad has a broken initialiser that must still be checked despite hidden init code.
var Bad Pos = func() (r int) { return -1 }

// twoPos returns two Pos values from one call.
func twoPos() (a, b Pos) { return func() int { return -1 }, one }

// Bad2 comes from a multi-result call.
var Bad2, _ = twoPos()

// goodWriter implements io.Writer with a verified Write.
type goodWriter struct{}

// Write discards bytes.
//
// @Ensures n = |p| And err = nil
func (goodWriter) Write(p []byte) (n int, err error) { return len(p), nil }

// badWriter implements io.Writer without a contract.
type badWriter struct{}

func (badWriter) Write(p []byte) (int, error) { return len(p) + 5, nil }

var GoodW io.Writer = goodWriter{}

var BadW io.Writer = badWriter{}
