// Package h1ok tests ordinary verified programs covering all five Step 1
// hiddenInitCode refinements (methodless named types & [0]func(), copy/append
// on codeless elements, private local struct/array writes, sealed reflect/sync
// metadata/wrappers & foreign homemade sentinel .Error(), and F5 local
// inertness propagation).
package h1ok

import (
	"errors"
	"fmt"
	"h1helper"
	"io"
	"reflect"
	"sync"
	"unique"
)

// 1. Methodless named types and [0]func().
type addrDetail struct {
	isV6 bool
	zone string
}

type singleRange struct {
	lo, hi rune
}

type noCmp struct {
	_ [0]func()
	n int
}

var (
	z4        = unique.Make(addrDetail{})
	z6        = unique.Make(addrDetail{isV6: true})
	noCmpText = fmt.Sprint(noCmp{n: 1})
)

// 2. Named byte-slice type with methods using copy and append during init.
type IP []byte

func (ip IP) String() string { return string(ip) }

var v4Prefix = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff}

func makeIP(a, b, c, d byte) IP {
	p := make(IP, 16)
	copy(p, v4Prefix)
	p[12], p[13], p[14], p[15] = a, b, c, d
	return append(p[:16], 0)[:16]
}

var loopbackIP = makeIP(127, 0, 0, 1)

// 3. Private local struct/array field writes (including generic helper & IIFE).
type Hook struct{}

func (Hook) Fire() {}

type handler struct {
	fn     func() int
	ranges []singleRange
}

func makeHandler[T any](v T) handler {
	var h handler
	h.fn = func() int { _ = v; return 1 }
	h.ranges = make([]singleRange, 2)
	h.ranges[0] = singleRange{lo: 'a', hi: 'z'}
	return h
}

var (
	handlerA = makeHandler[Hook](Hook{})
	handlerB = func() handler {
		var h handler
		h.fn = func() int { return 2 }
		return h
	}()
)

// 4. Sealed pure stdlib reflect/sync calls & foreign homemade sentinel .Error().
func genuineHookType() reflect.Type {
	t := reflect.TypeFor[Hook]()
	return t
}

var (
	hookTypeFor  = reflect.TypeFor[Hook]()
	hookElemType = reflect.TypeOf((*Hook)(nil)).Elem()
	hookValType  = reflect.ValueOf(Hook{}).Type()
	hookKind     = hookElemType.Kind()
	hookName     = genuineHookType().String()
	hookImpls    = reflect.TypeFor[int]().Implements(reflect.TypeFor[io.Reader]())
	lazyNums     = sync.OnceValue(func() []int { return []int{1, 2, 3} })
	lazyPair     = sync.OnceValues(func() (int, int) { return 4, 5 })
	eofText      = io.ErrUnexpectedEOF.Error()
	boxIntOk     = (*h1helper.Box[int]).Do(nil)
)

// 5. F5 local inertness propagation (mustNewOID-style, bare return, forward).
var errInvalidOID = errors.New("invalid OID")

func parseOID(n int) (int, error) {
	if n < 0 {
		return 0, errInvalidOID
	}
	return n, nil
}

func forwardOID(n int) (int, error) {
	return parseOID(n)
}

func bareOID(n int) (v int, err error) {
	if n < 0 {
		err = errInvalidOID
		return
	}
	v = n
	return
}

func mustOID(n int) int {
	v, err := forwardOID(n)
	if err != nil {
		panic(fmt.Sprintf("bad %d: %v", n, err))
	}
	if _, err2 := bareOID(n); err2 != nil {
		panic(fmt.Sprintf("bare %d: %v", n, err2))
	}
	return v
}

var oidGood = mustOID(7)

// Settled variables read by verified functions in both orders.
//
// @Ensures |t| = 3
func buildTable() (t []int) { return []int{10, 20, 30} }

var (
	table    = buildTable()
	ErrReady = errors.New("ready")
)

// ReadFirst reads table[2] and ErrReady.
//
// @Ensures ok
func ReadFirst() (v int, ok bool) {
	return table[2], ErrReady != nil
}

// ReadSecond reads table[0] and ErrReady in the opposite order.
//
// @Ensures ok
func ReadSecond() (ok bool, v int) {
	return ErrReady != nil, table[0]
}
