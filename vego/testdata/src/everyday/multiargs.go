package everyday

import (
	"errors"
	"fmt"

	"everydaylib"
)

// --- Helpers for g(f()) ---

// makePair returns (x, y).
//
// @Ensures a = x And b = y
func makePair(x, y int) (a, b int) {
	return x, y
}

// makeTriple returns (x, y, z).
//
// @Ensures a = x And b = y And c = z
func makeTriple(x, y, z int) (a, b, c int) {
	return x, y, z
}

// addTwo sums two bounded ints.
//
// @Requires -1000 <= a <= 1000 And -1000 <= b <= 1000
// @Ensures r = a + b
func addTwo(a, b int) (r int) {
	return a + b
}

// sumPrefix adds base and the length of rest.
//
// @Requires -1000 <= base <= 1000 And |rest| <= 100
// @Ensures r = base + |rest|
func sumPrefix(base int, rest ...int) (r int) {
	return base + len(rest)
}

// sumWithFirst adds base and rest[0] when |rest| > 0.
//
// @Requires -1000 <= base <= 1000 And |rest| = 2 And -1000 <= rest[0] <= 1000 And -1000 <= rest[1] <= 1000
// @Ensures r = base + rest[0] + rest[1]
func sumWithFirst(base int, rest ...int) (r int) {
	return base + rest[0] + rest[1]
}

type Adder struct {
	Bias int
}

// Add adds Bias + a + b.
//
// @Requires -1000 <= p.Bias <= 1000 And -1000 <= a <= 1000 And -1000 <= b <= 1000
// @Ensures r = p.Bias + a + b
func (p Adder) Add(a, b int) (r int) {
	return p.Bias + a + b
}

type TwoAdder interface {
	// @Requires -1000 <= a <= 1000 And -1000 <= b <= 1000
	// @Ensures r = a + b
	Add(a, b int) (r int)
}

// @Requires -1000 <= a <= 1000 And -1000 <= b <= 1000
// @Ensures r = a + b
type PairFn func(a, b int) (r int)

// --- Verifying g(f()) ---

// MultiArgPlain verifies g(f()) for a verified function.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func MultiArgPlain(x, y int) (r int) {
	return addTwo(makePair(x, y))
}

// MultiArgMethod verifies x.g(f()) for a method call.
//
// @Requires -1000 <= a.Bias <= 1000 And -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = a.Bias + x + y
func MultiArgMethod(a Adder, x, y int) (r int) {
	return a.Add(makePair(x, y))
}

// MultiArgVariadic verifies variadic packing of trailing results in g(f()).
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000 And -1000 <= z <= 1000
// @Ensures r = x + y + z And n = x + 2
func MultiArgVariadic(x, y, z int) (r, n int) {
	r = sumWithFirst(makeTriple(x, y, z))
	n = sumPrefix(makeTriple(x, y, z))
	return r, n
}

// MultiArgVariadicEmpty verifies variadic g(f()) with zero trailing arguments.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + 1
func MultiArgVariadicEmpty(x, y int) (r int) {
	return sumPrefix(makePair(x, y))
}

// MultiArgLiteral verifies an in-place function literal called with g(f()).
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func MultiArgLiteral(x, y int) (r int) {
	return func(a, b int) int {
		return a + b
	}(makePair(x, y))
}

// MultiArgFuncValue verifies calling a function value with g(f()).
//
// @Requires fn != nil And -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func MultiArgFuncValue(fn PairFn, x, y int) (r int) {
	return fn(makePair(x, y))
}

// MultiArgIfaceMethod verifies calling an interface method with g(f()).
//
// @Requires a != nil And -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func MultiArgIfaceMethod(a TwoAdder, x, y int) (r int) {
	return a.Add(makePair(x, y))
}

// recordInto stores a + b into dst.V.
//
// @Requires dst != nil And -1000 <= a <= 1000 And -1000 <= b <= 1000
// @Modifies dst
// @Ensures dst.V' = a + b
func recordInto(dst *Inner, a, b int) {
	dst.V = a + b
}

// makeTargetAndVals returns (dst, x, y).
//
// @Ensures p = dst And a = x And b = y
func makeTargetAndVals(dst *Inner, x, y int) (p *Inner, a, b int) {
	return dst, x, y
}

// MultiArgDefer verifies defer g(f()).
//
// @Requires dst != nil And -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Modifies dst
// @Ensures dst.V' = x + y
func MultiArgDefer(dst *Inner, x, y int) {
	defer recordInto(makeTargetAndVals(dst, x, y))
}

// swapPair returns (b, a).
//
// @Ensures x = b And y = a
func swapPair(a, b int) (x, y int) {
	return b, a
}

// MultiArgNested verifies g(h(f())).
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func MultiArgNested(x, y int) (r int) {
	return addTwo(swapPair(makePair(x, y)))
}

// --- Defective / Refused g(f()) ---

// MultiArgPrecondFails catches a precondition violation on g(f()).
//
// @Requires -1000 <= y <= 1000
// @Ensures True
func MultiArgPrecondFails(x, y int) (r int) {
	return addTwo(makePair(x, y)) // want `precondition of addTwo may not hold: -1000 <= a <= 1000`
}

// MultiArgPostcondFails catches a wrong postcondition on g(f()).
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x
func MultiArgPostcondFails(x, y int) (r int) {
	return addTwo(makePair(x, y)) // want `vego: postcondition may not hold: r = x`
}

// takeAnyInt takes (any, int).
//
// @Ensures True
func takeAnyInt(a any, b int) {}

// MultiArgIfaceConvRefused refuses implicit interface conversion in g(f()).
//
// @Ensures True
func MultiArgIfaceConvRefused(x, y int) {
	takeAnyInt(makePair(x, y)) // want `cannot verify MultiArgIfaceConvRefused`
}

// makeFmtArgs returns a format string and one arg.
//
// @Ensures f = "%d" And holds(x, int)
func makeFmtArgs() (f string, x any) {
	return "%d", 1
}

// MultiArgErrorfRefused refuses fmt.Errorf(f()).
//
// @Ensures True
func MultiArgErrorfRefused() (e error) {
	return fmt.Errorf(makeFmtArgs()) // want `a call with several results as the arguments of Errorf is not supported yet`
}

// makeErrPair returns two errors.
//
// @Ensures (a = nil -> x = nil) And (b = nil -> y = nil)
func makeErrPair(a, b error) (x, y error) {
	return a, b
}

// MultiArgErrorsIsRefused refuses errors.Is(f()).
//
// @Ensures True
func MultiArgErrorsIsRefused(a, b error) (ok bool) {
	return errors.Is(makeErrPair(a, b)) // want `a call with several results as the arguments of errors.Is is not supported yet`
}

// --- D3 soundness checks: ownership, memorigins, and termination ---

// exposeOwned returns an owner alongside its own owned slice.
//
// @Requires o != nil
// @Ensures r = o And s = o.items And within(s, o)
func exposeOwned(o *OwnedInner) (r *OwnedInner, s []int) {
	return o, o.items
}

// takeOwnerAndSlice takes an owner and a slice (which vego assumes are apart).
//
// @Requires o != nil
// @Ensures True
func takeOwnerAndSlice(o *OwnedInner, s []int) {}

// MultiArgOwnsAliasRefused catches passing an owner and its own owned slice via g(f()) (D3).
//
// @Requires o != nil
// @Ensures True
func MultiArgOwnsAliasRefused(o *OwnedInner) {
	takeOwnerAndSlice(exposeOwned(o)) // want `exposeOwned\(o\) is memory that o owns`
}

// returnIntAndGlobal returns (0, sharedInner) — result 0 has no memory, result 1 is an unknown global pointer.
//
// @Ensures n = 0 And p = sharedInner
func returnIntAndGlobal() (n int, p *Inner) {
	return 0, sharedInner
}

// storeSecondInto stores p into h.P.
//
// @Requires h != nil
// @Modifies h
// @Ensures h.P' = p
func storeSecondInto(h *NodeHolder, n int, p *Inner) {
	h.P = p
}

// returnTargetIntGlobal returns (h, 0, sharedInner).
//
// @Ensures out = h And n = 0 And p = sharedInner
func returnTargetIntGlobal(h *NodeHolder) (out *NodeHolder, n int, p *Inner) {
	return h, 0, sharedInner
}

// MultiArgMemOriginPollutes catches an unknown pointer in result 2 of g(f()) polluting memory (memorigins.unknownArgument).
//
// @Requires s != nil And h != nil
// @Modifies s, h
// @Ensures True
func MultiArgMemOriginPollutes(s SelfStore, h *NodeHolder) {
	storeSecondInto(returnTargetIntGlobal(h))
	useStoreWithHolder(s, h) // want `the footprint of what is passed to useStoreWithHolder as s may hold memory`
}

// @Ensures True
type UnitFn func()

// returnFnAndInt returns (fn, 0) so the code-holding value is result 0 and result 1 is int.
//
// @Ensures (fn = nil -> f = nil) And n = 0
func returnFnAndInt(fn UnitFn) (f UnitFn, n int) {
	return fn, 0
}

// callFirst calls its first parameter if non-nil.
//
// @Ensures True
func callFirst(fn UnitFn, n int) {
	if fn != nil {
		fn() // want `this call may not end`
	}
}

// MultiArgCycleCaught catches a non-terminating cycle through g(f()) where result 0 is UnitFn and result 1 is int (callgraph.go).
//
// @Ensures True
func MultiArgCycleCaught() {
	callFirst(returnFnAndInt(MultiArgCycleCaught)) // want `cannot verify MultiArgCycleCaught`
}

// --- S2-2: Multi-value calls to builtins (delete, copy, append, min) ---

// makeMapKeyPair returns (m, k).
//
// @Ensures out = m And key = k
func makeMapKeyPair(m map[int]int, k int) (out map[int]int, key int) {
	return m, k
}

// MultiArgDeleteRefused refuses delete(f()) without panicking (S2-2).
//
// @Modifies m
// @Ensures True
func MultiArgDeleteRefused(m map[int]int, k int) {
	delete(makeMapKeyPair(m, k)) // want `a call with several results as the arguments of delete is not supported yet`
}

// makeSlicePair returns (a, b).
//
// @Ensures outA = a And outB = b
func makeSlicePair(a, b []int) (outA, outB []int) {
	return a, b
}

// MultiArgCopyRefused refuses copy(f()) without panicking (S2-2).
//
// @Modifies a
// @Ensures True
func MultiArgCopyRefused(a, b []int) {
	copy(makeSlicePair(a, b)) // want `a call with several results as the arguments of copy is not supported yet`
}

// makeSliceElemPair returns (s, x).
//
// @Ensures out = s And v = x
func makeSliceElemPair(s []int, x int) (out []int, v int) {
	return s, x
}

// MultiArgAppendRefused refuses append(f()) without panicking (S2-2).
//
// @Modifies s
// @Ensures True
func MultiArgAppendRefused(s []int, x int) (r []int) {
	return append(makeSliceElemPair(s, x)) // want `a call with several results as the arguments of append is not supported yet`
}

// MultiArgMinRefused refuses min(f()) cleanly (S2-2).
//
// @Ensures True
func MultiArgMinRefused(x, y int) (r int) {
	return min(makePair(x, y)) // want `a call with several results as the arguments of min is not supported yet`
}

// --- T2-1: Interface-to-interface conversion (ssa.ChangeInterface) in g(f()) ---

type SubAdder interface {
	TwoAdder
	// @Ensures r = 0
	Zero() (r int)
}

// makeSubAndInt returns (s, x).
//
// @Ensures out = s And n = x
func makeSubAndInt(s SubAdder, x int) (out SubAdder, n int) {
	return s, x
}

// takeTwoAdderAndInt takes (TwoAdder, int).
//
// @Ensures True
func takeTwoAdderAndInt(a TwoAdder, n int) {}

// MultiArgIfaceToIfaceRefused refuses implicit interface-to-interface conversion
// (ssa.ChangeInterface) in g(f()), directly guarding evalMultiArgs (T2-1).
//
// @Ensures True
func MultiArgIfaceToIfaceRefused(s SubAdder, x int) {
	takeTwoAdderAndInt(makeSubAndInt(s, x)) // want `passing a result of makeSubAndInt\(s, x\) that converts from .*SubAdder to .*TwoAdder is not supported yet`
}

// --- T2-2: Cross-package trusted-call g(f()) cycle (callgraph.go bindArgsLoose) ---

// returnIntAndCallback returns (0, fn) so the callback is in result 1.
//
// @Ensures n = 0 And (fn = nil -> f = nil)
func returnIntAndCallback(fn everydaylib.Callback) (n int, f everydaylib.Callback) {
	return 0, fn
}

// MultiArgTrustedCycleCaught catches a non-terminating cycle through a
// cross-package trusted call g(f()), directly exercising bindArgsLoose tuple
// expansion in handedCode (T2-2).
//
// @Ensures True
func MultiArgTrustedCycleCaught() {
	everydaylib.RunWith(returnIntAndCallback(MultiArgTrustedCycleCaught)) // want `cannot verify MultiArgTrustedCycleCaught`
}
