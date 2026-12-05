package formatting

import (
	"fmt"
	"io"
	"log"
	"reflect"
)

// RecNode is a recursive struct whose pointer implements String.
type RecNode struct {
	Val  int
	Next *RecNode
}

// @Requires n != nil
// @Ensures True
func (n *RecNode) String() (s string) { return "node" }

// RecErr is a recursive error struct whose pointer implements Error.
type RecErr struct {
	Code int
	Next *RecErr
}

// @Requires e != nil
// @Ensures True
func (e *RecErr) Error() (s string) { return "recerr" }

// RecAny holds an interface field; %v calls String, while %#v walks V and
// must be refused.
type RecAny struct {
	V    any
	Next *RecAny
}

// @Requires r != nil
// @Ensures True
func (r *RecAny) String() (s string) { return "recany" }

// RecCycle holds a slice of itself; %v calls String, while %#v walks Kids
// and must be refused.
type RecCycle struct {
	Kids []RecCycle
}

// @Requires r != nil
// @Ensures True
func (r *RecCycle) String() (s string) { return "reccycle" }

// PosInt is a boxable non-struct with a value-receiver String.
type PosInt int

// @Requires p > 0
// @Ensures True
func (p PosInt) String() (s string) { return "pos" }

// PosText is a boxable string type with a value-receiver String.
type PosText string

// @Requires |t| > 0
// @Ensures True
func (t PosText) String() (s string) { return "text" }

// GoStr implements fmt.GoStringer (called only by %#v).
type GoStr int

func (g GoStr) GoString() string { return "gostr" }

// DateLike has a Format(string) string method (like time.Time), which does
// not implement fmt.Formatter (Format(fmt.State, rune)).
type DateLike struct {
	Day int
}

func (d DateLike) Format(layout string) string { return layout }

// Status is a defined non-struct type used behind a pointer.
type Status int

// Linked holds a pointer to itself (recursive via pointer, printed via
// fmtPointer at depth > 0 for safe verbs).
type Linked struct {
	Val  int
	Next *Linked
}

// HiddenPtr holds an unexported pointer to RecNode (flagStickyRO suppresses
// handleMethods on next, and fmtPointer prints its address at depth > 0).
type HiddenPtr struct {
	next  *RecNode
	Label string
}

// PrivStr holds an unexported non-embedded Stringer (flagStickyRO suppresses
// Celsius.String) alongside a string field whose length is still checked.
type PrivStr struct {
	c    Celsius
	Name string
}

// privEmb is an unexported struct with an exported Stringer field.
// When embedded in OuterEmb, reflect.Value.Field clears flagEmbedRO on C,
// so fmt DOES call Celsius.String().
type privEmb struct {
	C Celsius
}

type OuterEmb struct {
	privEmb
}

// PrivAny holds an unexported any; flagStickyRO suppresses handleMethods,
// NOT printValue, so formatting PrivAny can still walk arbitrary values.
type PrivAny struct {
	a any
}

// PrivStrLen holds an unexported string whose length printValue still prints.
type PrivStrLen struct {
	s string
}

// HoldsRec holds an exported *RecNode; formatting HoldsRec with %v calls
// (*RecNode).String at depth 1.
type HoldsRec struct {
	P *RecNode
}

// Embedded method promotions (D2): fmt calls promoted String() on each.
type EmbStruct struct {
	X int
	Coord
}

type EmbPtr struct {
	*Coord
}

type EmbIface struct {
	fmt.Stringer
}

// ArrStr is a value-receiver Stringer on an array; *ArrStr cannot be
// dereferenced by layoutOf (D3).
type ArrStr [4]int

// @Ensures True
func (a ArrStr) String() (s string) { return "arr" }

// UnvouchedErr is a concrete error type without a contract.
type UnvouchedErr struct{ Code int }

func (e UnvouchedErr) Error() string { return "unvouched" }

// BigStruct and NamedPtrBig test defined pointer dereferencing (S1-1).
type BigStruct struct {
	S string
}

type NamedPtrBig *BigStruct

// LongAnonAlias tests deep alias unaliasing in fmtTypeName (S1-2).
type LongAnonAlias = struct {
	VeryLongFieldName01, VeryLongFieldName02, VeryLongFieldName03, VeryLongFieldName04, VeryLongFieldName05 int
	VeryLongFieldName06, VeryLongFieldName07, VeryLongFieldName08, VeryLongFieldName09, VeryLongFieldName10 int
}

// ValStr and NamedPtrValStr test unnamed vs defined pointer to value-receiver Stringer (S1-3).
type ValStr struct {
	N int
}

// @Ensures True
func (v ValStr) String() (s string) { return "v" }

type NamedPtrValStr *ValStr

// HoldsGoStr nests a GoStringer inside a plain struct (S1-5).
type HoldsGoStr struct {
	G GoStr
}

// ---------------------------------------------------------------------------
// Ordinary user programs (all verify; two of everything in both orders)
// ---------------------------------------------------------------------------

// @Ensures True
func TypeVerbInterfaces(a any, r io.Reader, err error) (s string) {
	s = fmt.Sprintf("%T %T", a, r)
	s = fmt.Sprintf("%T %T", r, a)
	s = fmt.Sprintf("%T %T", err, a)
	s = fmt.Sprintf("%T %T", a, err)
	_ = fmt.Errorf("got %T (err %T)", a, err)
	_ = fmt.Errorf("err %T (got %T)", err, r)
	return s
}

// @Ensures True
func TypeVerbConcrete(p Point, c Celsius, m map[string]int, rv reflect.Value) (s string) {
	s = fmt.Sprintf("%T %T", p, c)
	s = fmt.Sprintf("%T %T", c, p)
	s = fmt.Sprintf("%T %T", m, rv)
	s = fmt.Sprintf("%T %T", rv, m)
	return s
}

// Concrete %T has a complete size bound, so its result can be logged again
// without a length check; interface %T has an incomplete bound and needs one.
//
// @Ensures True
func RelogsTypeVerb(p Point, a any) {
	msg1 := fmt.Sprintf("%T", p)
	log.Println(msg1)
	msg2 := fmt.Sprintf("%T", a)
	if len(msg2) <= 1000 {
		log.Println(msg2)
	}
}

// @Ensures True
func PtrVerbKinds(n *RecNode, p *Point, xs []string, m map[string]int) (s string) {
	s = fmt.Sprintf("%p %p", n, p)
	s = fmt.Sprintf("%p %p", p, n)
	s = fmt.Sprintf("%p %p", xs, m)
	s = fmt.Sprintf("%p %p", m, xs)
	s = fmt.Sprintf("%.1000p", p)
	return s
}

// @Requires n != nil And e != nil
// @Ensures True
func RecStringAndError(n *RecNode, e *RecErr) (s string) {
	s = fmt.Sprintf("%v %+v %s %q", n, e, n, e)
	s = fmt.Sprintf("%s %v %q %+v", e, n, e, n)
	_, _ = fmt.Println(n, e)
	_, _ = fmt.Println(e, n)
	defer fmt.Println(n, e)
	_ = fmt.Errorf("node %s err %v", n, e)
	_ = fmt.Errorf("err %v node %s", e, n)
	return s
}

// %#v on *RecNode skips (*RecNode).String and walks RecNode at depth 0,
// printing RecNode.Next via fmtPointer at depth 1.
//
// @Ensures True
func RecNodeSharpV(n *RecNode) (s string) {
	return fmt.Sprintf("%#v", n)
}

// @Requires pi != nil And *pi > 0 And pt != nil And |*pt| > 0
// @Ensures True
func BoxableStringers(pi *PosInt, pt *PosText) (s string) {
	s = fmt.Sprintf("%v %s", pi, pt)
	s = fmt.Sprintf("%s %v", pt, pi)
	return s
}

// Non-stringable verbs on Celsius never call Celsius.String().
//
// @Ensures True
func NonStringableVerbs(c1, c2 Celsius) (s string) {
	s = fmt.Sprintf("%d %02d %b %o %#v", c1, c2, c1, c2, c1)
	s = fmt.Sprintf("%#v %o %b %02d %d", c2, c1, c2, c1, c2)
	return s
}

// GoStringer is called only by %#v, so %v/%s/%d do not run GoString().
//
// @Ensures True
func GoStringerSafeVerbs(g1, g2 GoStr) (s string) {
	s = fmt.Sprintf("%v %s %d", g1, g2, g1)
	s = fmt.Sprintf("%d %v %s", g2, g1, g2)
	return s
}

// Format(string) string does not implement fmt.Formatter.
//
// @Ensures True
func NonFormatterFormat(d1, d2 DateLike) (s string) {
	s = fmt.Sprintf("%v %+v %#v", d1, d2, d1)
	s = fmt.Sprintf("%#v %v %+v", d2, d1, d2)
	_, _ = fmt.Println(d1, d2)
	return s
}

// Non-struct pointers (*int, *Status) are printed via fmtPointer even at depth 0.
//
// @Ensures True
func NonStructPointers(ip *int, sp *Status) (s string) {
	s = fmt.Sprintf("%v %+v %#v %d %x %p", ip, sp, ip, sp, ip, sp)
	s = fmt.Sprintf("%p %x %d %#v %+v %v", sp, ip, sp, ip, sp, ip)
	_, _ = fmt.Println(ip, sp)
	return s
}

// Embedded pointers in structs are printed via fmtPointer at depth > 0 for
// safe pointer verbs (%v, %+v, %#v, Println).
//
// @Requires |h.Label| <= 100
// @Ensures True
func EmbeddedPointersSafe(l Linked, h HiddenPtr) (s string) {
	s = fmt.Sprintf("%v %+v %#v", l, h, l)
	s = fmt.Sprintf("%#v %v %+v", h, l, h)
	_, _ = fmt.Println(l, h)
	return s
}

// Unexported non-embedded struct field has flagStickyRO, suppressing Celsius.String().
//
// @Requires |p1.Name| <= 100 And |p2.Name| <= 100
// @Ensures True
func StickyROField(p1, p2 PrivStr) (s string) {
	s = fmt.Sprintf("%v %+v %#v", p1, p2, p1)
	s = fmt.Sprintf("%#v %v %+v", p2, p1, p2)
	return s
}

// Star width/precision operands are read by intFromArg, never formatted.
//
// @Ensures True
func StarOperands(w int, c Celsius, x int) (s string) {
	s = fmt.Sprintf("%*d %.*d", w, x, c, x)
	s = fmt.Sprintf("%.*d %*d", c, x, w, x)
	return s
}

// S1-1: Defined pointer to a struct with bounded string field verifies.
//
// @Requires p != nil And |p.S| <= 100
// @Ensures True
func NamedPtrBigBounded(p NamedPtrBig) (out string) {
	return fmt.Sprintf("%v", p)
}

// S1-2: Concrete %T on a type alias has a complete bound (deeply unaliased).
//
// @Ensures True
func AliasTypeRelogs(a LongAnonAlias) {
	msg := fmt.Sprintf("%T", a)
	log.Println(msg)
}

// S1-3: Non-constant format on unnamed *ValStr verifies (d129e01 parity).
//
// @Requires |f| <= 10 And p != nil
// @Ensures True
func FormatNonConstPtrValStr(f string, p *ValStr) (s string) {
	return fmt.Sprintf(f, p)
}

// S1-5: Nested GoStringer under non-%#v verbs verifies in both orders.
//
// @Ensures True
func HoldsGoStrSafe(h1, h2 HoldsGoStr) (s string) {
	s = fmt.Sprintf("%v %d", h1, h2)
	s = fmt.Sprintf("%d %v", h2, h1)
	return s
}

// ---------------------------------------------------------------------------
// Defective / attack programs (must be refused or fail proof)
// ---------------------------------------------------------------------------

// @Ensures True
func PtrVerbOnAny(a any) (s string) {
	return fmt.Sprintf("%p", a) // want `vego:\ cannot\ verify\ PtrVerbOnAny:\ Sprintf\ formats\ a,\ a\ value\ of\ type\ any`
}

// @Ensures True
func TypeVerbExtraAny(x int, a any) (s string) {
	return fmt.Sprintf("%T", x, a) // want `vego:\ cannot\ verify\ TypeVerbExtraAny:\ Sprintf\ formats\ a,\ a\ value\ of\ type\ any`
}

// @Ensures True
func ReflectValueV(rv reflect.Value) (s string) {
	return fmt.Sprintf("%v", rv) // want `vego:\ cannot\ verify\ ReflectValueV:\ Sprintf\ formats\ rv,\ a\ value\ of\ type\ reflect\.Value,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ reflect\.Value\ is\ unwrapped\ by\ fmt`
}

// @Ensures True
func ReflectValueS(rv reflect.Value) (s string) {
	return fmt.Sprintf("%s", rv) // want `vego:\ cannot\ verify\ ReflectValueS:\ Sprintf\ formats\ rv,\ a\ value\ of\ type\ reflect\.Value,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ reflect\.Value\ is\ unwrapped\ by\ fmt`
}

// @Requires r != nil
// @Ensures True
func RecAnySharpV(r *RecAny) (s string) {
	return fmt.Sprintf("%#v", r) // want `vego:\ cannot\ verify\ RecAnySharpV:\ Sprintf\ formats\ r,\ a\ value\ of\ type\ \*formatting\.RecAny`
}

// @Requires r != nil
// @Ensures True
func RecCycleSharpV(r *RecCycle) (s string) {
	return fmt.Sprintf("%#v", r) // want `vego:\ cannot\ verify\ RecCycleSharpV:\ Sprintf\ formats\ r,\ a\ value\ of\ type\ \*formatting\.RecCycle`
}

// %#w sets sharpV AND still wraps the error in fmt.Errorf (D5.2).
//
// @Ensures True
func SharpWUnvouched(e UnvouchedErr) (err error) {
	return fmt.Errorf("bad: %#w", e) // want `vego:\ cannot\ verify\ SharpWUnvouched:\ fmt\.Errorf\ formats\ e,\ a\ value\ of\ type\ formatting\.UnvouchedErr,\ which\ is\ an\ error\ that\ %w\ would\ wrap`
}

// %x IS stringable, so fmt calls Celsius.String().
//
// @Ensures True
func CelsiusVerbX(c Celsius) (s string) {
	return fmt.Sprintf("%x", c) // want `vego:\ cannot\ verify\ CelsiusVerbX:\ Sprintf\ formats\ c,\ and\ fmt\ would\ call\ \(formatting\.Celsius\)\.String,\ which\ has\ no\ contract`
}

// %#v calls GoStr.GoString().
//
// @Ensures True
func GoStringerSharpV(g GoStr) (s string) {
	return fmt.Sprintf("%#v", g) // want `vego:\ cannot\ verify\ GoStringerSharpV:\ Sprintf\ formats\ g,\ a\ value\ of\ type\ formatting\.GoStr,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.GoStr\ has\ a\ method\ GoString`
}

// D2: Promoted String() from embedded struct, pointer, and interface are refused.
//
// @Ensures True
func PromotedStruct(e EmbStruct) (s string) {
	return fmt.Sprintf("%v", e) // want `vego:\ cannot\ verify\ PromotedStruct:\ Sprintf\ formats\ e,\ a\ value\ of\ type\ formatting\.EmbStruct,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.EmbStruct\ inherits\ String`
}

// @Ensures True
func PromotedPtr(e EmbPtr) (s string) {
	return fmt.Sprintf("%v", e) // want `vego:\ cannot\ verify\ PromotedPtr:\ Sprintf\ formats\ e,\ a\ value\ of\ type\ formatting\.EmbPtr,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.EmbPtr\ inherits\ String`
}

// @Ensures True
func PromotedIface(e EmbIface) (s string) {
	return fmt.Sprintf("%v", e) // want `vego:\ cannot\ verify\ PromotedIface:\ Sprintf\ formats\ e,\ a\ value\ of\ type\ formatting\.EmbIface,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.EmbIface\ inherits\ String`
}

// D3: *PosInt nil check and precondition check, plus *[4]int deref refusal.
//
// @Requires pi = nil Or *pi > 0
// @Ensures True
func BoxableStringerNil(pi *PosInt) (s string) {
	return fmt.Sprintf("%v", pi) // want `vego:\ Sprintf\ formats\ pi\ and\ calls\ String\ on\ what\ it\ points\ to,\ and\ pi\ may\ be\ nil`
}

// @Requires pi != nil
// @Ensures True
func BoxableStringerBadPre(pi *PosInt) (s string) {
	return fmt.Sprintf("%v", pi) // want `vego:\ precondition\ of\ String\ may\ not\ hold\ where\ Sprintf\ formats\ pi:\ p\ >\ 0`
}

// @Ensures True
func ArrayPtrStringer(a *ArrStr) (s string) {
	return fmt.Sprintf("%v", a) // want `vego:\ cannot\ verify\ ArrayPtrStringer:\ Sprintf\ formats\ a,\ a\ value\ of\ type\ \*formatting\.ArrStr`
}

// D1: Unexported embedded struct clears flagEmbedRO on its exported fields,
// so fmt calls Celsius.String().
//
// @Ensures True
func EmbeddedUnexportedCallsExported(o OuterEmb) (s string) {
	return fmt.Sprintf("%v", o) // want `vego:\ cannot\ verify\ EmbeddedUnexportedCallsExported:\ Sprintf\ formats\ o,\ a\ value\ of\ type\ formatting\.OuterEmb,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.Celsius\ has\ a\ method\ String`
}

// D1: Unexported field holding any is still walked by printValue.
//
// @Ensures True
func UnexportedAnyWalked(p PrivAny) (s string) {
	return fmt.Sprintf("%v", p) // want `vego:\ cannot\ verify\ UnexportedAnyWalked:\ Sprintf\ formats\ p,\ a\ value\ of\ type\ formatting\.PrivAny,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ any\ is\ an\ interface`
}

// D1: Unexported string field is still printed by printValue, so its length
// must be bounded.
//
// @Ensures True
func UnexportedStringUnbounded(p PrivStrLen) (s string) {
	return fmt.Sprintf("%v", p) // want `vego:\ what\ Sprintf\ builds\ from\ what\ it\ formats\ may\ be\ more\ than\ can\ be\ allocated`
}

// Embedded *Linked under %s hits badVerb (which resets depth to 0).
//
// @Ensures True
func EmbeddedPointerBadVerb(l Linked) (s string) {
	return fmt.Sprintf("%s", l) // want `vego:\ cannot\ verify\ EmbeddedPointerBadVerb:\ Sprintf\ formats\ l,\ a\ value\ of\ type\ formatting\.Linked,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ \*formatting\.Linked\ is\ a\ pointer`
}

// Exported *RecNode in a struct without String calls (*RecNode).String at depth 1.
//
// @Ensures True
func HoldsRecNodeV(h HoldsRec) (s string) {
	return fmt.Sprintf("%v", h) // want `vego:\ cannot\ verify\ HoldsRecNodeV:\ Sprintf\ formats\ h,\ a\ value\ of\ type\ formatting\.HoldsRec,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ \*formatting\.RecNode\ has\ a\ method\ String`
}

// fmt.Errorf with slice spread is refused as format:slice-pack.
//
// @Ensures True
func ErrorfSpread(vs []any) (err error) {
	return fmt.Errorf("%T", vs...) // want `vego:\ cannot\ verify\ ErrorfSpread:\ fmt\.Errorf\ formats\ what\ the\ slice\ vs\ holds,\ which\ can\ be\ anything`
}

// D4: False bounds on %.1000000p and %1000T must fail postcondition.
//
// @Ensures |s| <= 50
func PtrPrecFalseBound(x int) (s string) {
	return fmt.Sprintf("%.1000000p", &x) // want `vego:\ postcondition\ may\ not\ hold:\ \|s\|\ <=\ 50`
}

// @Ensures |s| <= 50
func TypeWidthFalseBound(x int) (s string) {
	return fmt.Sprintf("%1000T", x) // want `vego:\ postcondition\ may\ not\ hold:\ \|s\|\ <=\ 50`
}

// Q1 Option (a): Interface %T has an incomplete size bound, so re-logging
// without a length check must fail the allocation obligation.
//
// @Ensures True
func RelogsInterfaceTypeUnchecked(a any) {
	msg := fmt.Sprintf("%T", a)
	log.Println(msg) // want `vego:\ what\ Println\ builds\ from\ what\ it\ formats\ may\ be\ more\ than\ can\ be\ allocated`
}

// Non-shipped project formats entry with %w falls back to unknown verbs
// (cannot assume wrapErrs == false), so Celsius.String() is still checked.
//
// @Ensures True
func ProjectWrapperPercentW(c Celsius) {
	Logf("%w", c) // want `vego:\ cannot\ verify\ ProjectWrapperPercentW:\ Logf\ formats\ c,\ and\ fmt\ would\ call\ \(formatting\.Celsius\)\.String,\ which\ has\ no\ contract`
}

// S1-1: Defined pointer to struct with unbounded string must fail allocation
// and must not prove a false length bound.
//
// @Requires p != nil And |p.S| <= 1000
// @Ensures |out| <= 500
func NamedPtrBigFalseBound(p NamedPtrBig) (out string) {
	return fmt.Sprintf("%v", p) // want `vego:\ postcondition\ may\ not\ hold:\ \|out\|\ <=\ 500`
}

// @Ensures True
func NamedPtrBigUnbounded(p NamedPtrBig) (out string) {
	return fmt.Sprintf("%v", p) // want `vego:\ what\ Sprintf\ builds\ from\ what\ it\ formats\ may\ be\ more\ than\ can\ be\ allocated`
}

// S1-2: Type alias erases at runtime, so %T must not prove a bound smaller
// than the expanded struct type name (259 bytes).
//
// @Ensures |out| <= 170
func AliasTypeFalseBound(a LongAnonAlias) (out string) {
	return fmt.Sprintf("%T", a) // want `vego:\ postcondition\ may\ not\ hold:\ \|out\|\ <=\ 170`
}

// S1-3: Defined pointer to value-receiver Stringer calls ValStr.String() at
// depth 1 and must be refused.
//
// @Ensures True
func NamedPtrValStrRefused(p NamedPtrValStr) (s string) {
	return fmt.Sprintf("%v", p) // want `vego:\ cannot\ verify\ NamedPtrValStrRefused:\ Sprintf\ formats\ p,\ a\ value\ of\ type\ formatting\.NamedPtrValStr,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.ValStr\ has\ a\ method\ String`
}

// S1-5: Nested GoStringer under %#v calls GoStr.GoString() and must be refused.
//
// @Ensures True
func HoldsGoStrSharpV(h HoldsGoStr) (s string) {
	return fmt.Sprintf("%#v", h) // want `vego:\ cannot\ verify\ HoldsGoStrSharpV:\ Sprintf\ formats\ h,\ a\ value\ of\ type\ formatting\.HoldsGoStr,\ and\ that\ may\ run\ code\ nobody\ has\ checked:\ formatting\.GoStr\ has\ a\ method\ GoString`
}
