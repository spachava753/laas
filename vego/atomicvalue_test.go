package vego

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/types"
	"io"
	"math/rand"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/spachava753/laas/vego/internal/logic"
)

// refusedProbe is a value whose every method records a problem, for an
// entry that claims its function runs nothing of what it is handed: it has
// the methods of lookedFor and Read and Write.
type refusedProbe struct{ log *keptLog }

func (p *refusedProbe) no(method string) { p.log.refuse(method + " of a refusedProbe") }

func (p *refusedProbe) Read([]byte) (int, error)          { p.no("Read"); return 0, io.EOF }
func (p *refusedProbe) Write([]byte) (int, error)         { p.no("Write"); return 0, nil }
func (p *refusedProbe) String() string                    { p.no("String"); return "" }
func (p *refusedProbe) Error() string                     { p.no("Error"); return "" }
func (p *refusedProbe) Format(fmt.State, rune)            { p.no("Format") }
func (p *refusedProbe) GoString() string                  { p.no("GoString"); return "" }
func (p *refusedProbe) WriteString(string) (int, error)   { p.no("WriteString"); return 0, nil }
func (p *refusedProbe) ReadFrom(io.Reader) (int64, error) { p.no("ReadFrom"); return 0, nil }
func (p *refusedProbe) WriteTo(io.Writer) (int64, error)  { p.no("WriteTo"); return 0, nil }
func (p *refusedProbe) Unwrap() error                     { p.no("Unwrap"); return nil }
func (p *refusedProbe) Is(error) bool                     { p.no("Is"); return false }
func (p *refusedProbe) As(any) bool                       { p.no("As"); return false }
func (p *refusedProbe) Timeout() bool                     { p.no("Timeout"); return false }
func (p *refusedProbe) Temporary() bool                   { p.no("Temporary"); return false }
func (p *refusedProbe) Close() error                      { p.no("Close"); return nil }
func (p *refusedProbe) Flush() error                      { p.no("Flush"); return nil }

// checkValueLoad runs the entry of (*sync/atomic.Value).Load: a Value that
// holds a refusedProbe, or nothing, is loaded, which must run nothing of
// the probe and return what was stored, nil when nothing was.
func checkValueLoad(t *testing.T, pv *pkgVerifier, pkg *types.Package, key string) {
	fn := contractOfKey(t, pv, pkg, key)
	rng := rand.New(rand.NewSource(1))
	checked := 0
	for range 200 {
		k := &keptLog{}
		var v atomic.Value
		probe := &refusedProbe{log: k}
		stored := rng.Intn(2) == 0
		if stored {
			v.Store(any(probe))
		}
		c := &sequenceCheck{t: t, pv: pv, fn: fn, given: map[*types.Var]*logic.Term{fn.params[0]: reference(false)}}
		if !c.holds(fn.requires) {
			continue
		}
		var got any
		within(t, k, key, func() { got = v.Load() })
		k.check()
		if stored && got != any(probe) || !stored && got != nil {
			t.Fatalf("Load returned %v, stored %v", got, stored)
		}
		c.results = []*logic.Term{reference(got == nil)}
		c.ensure(key)
		checked++
	}
	if checked == 0 {
		t.Fatalf("no call of %s met its requires", key)
	}
}

// checkPointerLoad runs the shipped entry of (*sync/atomic.Pointer[T]).Load
// across multiple element types (including harnessPoint and harnessLevel whose
// methods panic if called), verifying that Load runs no method of T and meets
// its contract, and that typeArgProblem refuses code-holding and stateful T.
func checkPointerLoad(t *testing.T, pv *pkgVerifier, pkg *types.Package, key string) {
	kit := newHarnessTypes(pv.pass.Pkg)
	entry := pv.entryFor(key)
	ptrObj := pkg.Scope().Lookup("Pointer").(*types.TypeName)
	instantiateLoad := func(elem types.Type) *types.Func {
		instType, err := types.Instantiate(nil, ptrObj.Type(), []types.Type{elem}, true)
		if err != nil {
			t.Fatalf("instantiate atomic.Pointer[%s]: %v", elem, err)
		}
		found, _, _ := types.LookupFieldOrMethod(types.NewPointer(instType), true, pkg, "Load")
		m := found.(*types.Func)
		origin, targs := methodTypeArgs(m)
		if origin == nil {
			t.Fatalf("methodTypeArgs(%s) returned nil", m.FullName())
		}
		return pv.instantiateMethod(m, origin, targs)
	}
	// Verify typeArgProblem refuses code-holding any.
	anyInst := instantiateLoad(types.Universe.Lookup("any").Type())
	if problem := pv.typeArgProblem(pv.instanceOf[anyInst], entry); !strings.Contains(problem, "interface value") {
		t.Errorf("at T = any, expected code refusal, got %q", problem)
	}
	// Verify valid classes have usable contracts with zero defects.
	for _, class := range []string{"int", "level", "struct", "zero struct"} {
		inst := instantiateLoad(kit.classType(class))
		if problem := pv.typeArgProblem(pv.instanceOf[inst], entry); problem != "" {
			t.Errorf("at T = %s, unexpected typeArgProblem: %s", class, problem)
			continue
		}
		fn := pv.trustedContract(inst)
		for _, defect := range fn.defects {
			t.Errorf("at T = %s, contract cannot be used: %s", class, defect)
		}
	}
	// Exercise real atomic.Pointer[harnessPoint] and atomic.Pointer[harnessLevel]
	// calls to confirm no method of T is called and returned pointer matches.
	rng := rand.New(rand.NewSource(1))
	calledMethods = nil
	for range 100 {
		var p atomic.Pointer[harnessPoint]
		var want *harnessPoint
		if rng.Intn(2) == 0 {
			want = &harnessPoint{X: rng.Intn(10), Y: rng.Intn(10)}
			p.Store(want)
		}
		if got := p.Load(); got != want {
			t.Fatalf("atomic.Pointer[harnessPoint].Load() = %v, want %v", got, want)
		}
		var pl atomic.Pointer[harnessLevel]
		var wantL *harnessLevel
		if rng.Intn(2) == 0 {
			lv := harnessLevel(rng.Intn(5))
			wantL = &lv
			pl.Store(wantL)
		}
		if got := pl.Load(); got != wantL {
			t.Fatalf("atomic.Pointer[harnessLevel].Load() = %v, want %v", got, wantL)
		}
	}
	if len(calledMethods) > 0 {
		t.Errorf("%s called methods %v of its type argument", key, calledMethods)
	}
}

// checkContextWithoutCancel runs the entry of context.WithoutCancel: given a
// probedContext (or Background, or nil), WithoutCancel must run nothing of
// parent, return a non-nil context whose Err is nil, Done is nil, Deadline
// is zero/false, and whose Value delegates only to parent.Value.
func checkContextWithoutCancel(t *testing.T, pv *pkgVerifier, pkg *types.Package, key string) {
	fn := contractOfKey(t, pv, pkg, key)
	rng := rand.New(rand.NewSource(1))
	checked := 0
	for range 200 {
		k := &keptLog{}
		var parent context.Context
		isProbed := false
		switch rng.Intn(5) {
		case 0:
		case 1:
			parent = context.Background()
		default:
			isProbed = true
			parent = probedContext{report: func(what string) { k.called(what) }}
		}
		c := &sequenceCheck{t: t, pv: pv, fn: fn, given: map[*types.Var]*logic.Term{fn.params[0]: reference(parent == nil)}}
		if !c.holds(fn.requires) {
			continue
		}
		var got context.Context
		within(t, k, key, func() { got = context.WithoutCancel(parent) })
		k.check()
		if got == nil || got.Err() != nil || got.Done() != nil {
			t.Fatalf("WithoutCancel returned %v (err=%v, done=%v)", got, got.Err(), got.Done())
		}
		if _, ok := got.Deadline(); ok {
			t.Fatal("WithoutCancel returned a context with a deadline")
		}
		if isProbed {
			// Value must call only parent.Value, never any method of lookedFor.
			valueCalled := false
			p := probedContext{report: func(what string) {
				if what == "Value of the request's context" {
					valueCalled = true
					return
				}
				t.Fatalf("WithoutCancel.Value called %s", what)
			}}
			_ = context.WithoutCancel(p).Value("k")
			if !valueCalled {
				t.Fatal("WithoutCancel.Value did not delegate to parent.Value")
			}
		}
		c.results = []*logic.Term{reference(got == nil)}
		c.fresh = map[*types.Var]bool{fn.results[0]: true}
		c.ensure(key)
		checked++
	}
	if checked < 100 {
		t.Fatalf("only %d calls of %s were checked", checked, key)
	}
}

// errorsProbe implements error plus all 14 lookedFor methods, failing on any
// method other than those allowed by the current errors.Is/As/AsType/Unwrap
// call.
type errorsProbe struct {
	t           *testing.T
	allowIs     bool
	allowAs     bool
	allowUnwrap bool
	inner       error
}

func (p *errorsProbe) fail(m string) { p.t.Fatalf("errors helper unexpectedly called %s", m) }

func (p *errorsProbe) Error() string                     { p.fail("Error"); return "" }
func (p *errorsProbe) String() string                    { p.fail("String"); return "" }
func (p *errorsProbe) Format(fmt.State, rune)            { p.fail("Format") }
func (p *errorsProbe) GoString() string                  { p.fail("GoString"); return "" }
func (p *errorsProbe) WriteString(string) (int, error)   { p.fail("WriteString"); return 0, nil }
func (p *errorsProbe) ReadFrom(io.Reader) (int64, error) { p.fail("ReadFrom"); return 0, nil }
func (p *errorsProbe) WriteTo(io.Writer) (int64, error)  { p.fail("WriteTo"); return 0, nil }
func (p *errorsProbe) Timeout() bool                     { p.fail("Timeout"); return false }
func (p *errorsProbe) Temporary() bool                   { p.fail("Temporary"); return false }
func (p *errorsProbe) Close() error                      { p.fail("Close"); return nil }
func (p *errorsProbe) Flush() error                      { p.fail("Flush"); return nil }
func (p *errorsProbe) Is(error) bool {
	if !p.allowIs {
		p.fail("Is")
	}
	return false
}
func (p *errorsProbe) As(any) bool {
	if !p.allowAs {
		p.fail("As")
	}
	return false
}
func (p *errorsProbe) Unwrap() error {
	if !p.allowUnwrap {
		p.fail("Unwrap")
	}
	return p.inner
}

// TestProbeErrorsWrap confirms that errors.Is, errors.As, errors.AsType,
// and errors.Unwrap call only Is/As and Unwrap on their first argument, as
// errorsErrMethods in callgraph.go models.
func TestProbeErrorsWrap(t *testing.T) {
	pIs := &errorsProbe{t: t, allowIs: true, allowUnwrap: true, inner: io.EOF}
	if !errors.Is(pIs, io.EOF) {
		t.Fatal("errors.Is did not find wrapped io.EOF")
	}
	var se *json.SyntaxError
	pAs := &errorsProbe{t: t, allowAs: true, allowUnwrap: true, inner: &json.SyntaxError{}}
	if !errors.As(pAs, &se) {
		t.Fatal("errors.As did not find wrapped *json.SyntaxError")
	}
	if _, ok := errors.AsType[*json.SyntaxError](pAs); !ok {
		t.Fatal("errors.AsType did not find wrapped *json.SyntaxError")
	}
	pUnwrap := &errorsProbe{t: t, allowUnwrap: true, inner: io.EOF}
	if errors.Unwrap(pUnwrap) != io.EOF {
		t.Fatal("errors.Unwrap did not return inner error")
	}
}
