// Package gwg has generic functions and methods whose bodies run methods of
// interfaces they are handed (F17 of the review of step 1 of F43).
package gwg

// I has Big.
type I interface {
	// @Ensures True
	Big() (n int)
}

// Run calls h.Big and f(x). Its signature has three parameters and returns
// int, so it cannot be a func(rune) bool.
func Run[T any](x T, f func(T) int, h I) int {
	if h != nil {
		h.Big()
	}
	return f(x)
}

// StepI has Step.
type StepI interface {
	// @Ensures True
	Step() (n int)
}

// Caller holds a StepI and calls its Step from its generic Apply method.
type Caller[T any] struct{ H StepI }

// Apply calls H.Step. As a method or method value for T = rune, its
// signature is func(rune) int.
func (c Caller[T]) Apply(x T) int {
	if c.H != nil {
		return c.H.Step()
	}
	return 0
}

// Call calls h.Step. Instantiated for T = rune, its signature is
// func(rune, StepI) int.
func Call[T any](x T, h StepI) int {
	if h != nil {
		return h.Step()
	}
	return 0
}

// CallTag calls h.Step with a struct tag containing '|' after a type
// parameter (F18 of the review of step 1): funcs keys must not split on '|'.
func CallTag[T any](x T, s struct {
	A int `v:"a|b"`
}, h StepI) int {
	if h != nil {
		return h.Step()
	}
	return 0
}

// Plain is verified so that the package builds its graph.
//
// @Ensures True
func Plain() (n int) { return 0 }
