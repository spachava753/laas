package vego

import (
	"fmt"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spachava753/laas/vego/internal/logic"
)

// What fmt builds must be something the runtime can allocate. fmt grows a
// buffer with append and panics, as append does, when the capacity the
// runtime picks for it is more than can be allocated. So at each call of a
// function that formats, vego proves a bound on the bytes fmt writes, from
// the format and from the lengths of the strings and slices it formats.
//
// The bound counts what the logic has terms for. What it has none for is
// left to an assumption in the guide: the text of an error, what a String or
// Error method returns, the elements of slices held in a slice or a struct
// that is itself an element of a slice (a []string, a [][]int), and the
// prefix and header a logger adds. What the bound counts of these is only
// what lies around them: brackets, separators, widths, and type names.

// fmtMaxWidth is the largest width or precision fmt uses: it reads digits
// while the number so far is at most a million, so one more digit after a
// million is read too.
const fmtMaxWidth = 10_000_009

// fmtSpec is what the bound needs to know of a format.
type fmtSpec struct {
	// verbs is how many verbs the format has, at most, and length the
	// bytes it has; for a format that is not a constant, both are its
	// length.
	verbs, length *logic.Term
	// width and precision are the largest that any verb uses.
	width, precision int64
	// expands is set when a verb may write a string or a byte slice at more
	// than one byte for each of its bytes: q, x, X, or # with v.
	expands bool
	// line is set for the functions without a format, which print each
	// operand once with %v, with a separator between and a newline. A
	// format that is not a constant has as many verbs as bytes, each with
	// the largest width and precision, any of which may be q or x.
	line bool
}

// fmtPointerCost is what a pointer to a struct takes beyond the struct.
const fmtPointerCost = 8

// fmtVerbCost bounds what a verb writes apart from its operand: a wrapper
// such as %!d(MISSING), %!(BADWIDTH), or %!(NOVERB), and the separator
// and parenthesis of %!(EXTRA ...).
const fmtVerbCost = 32

// constantSpec reads a format that is a constant. Every '%' starts a verb;
// counting a %% or a verb that fmt refuses as a verb only makes the bound
// larger. Width and precision are the numbers written after a '%', or the
// largest fmt uses where one is given by an operand with '*'.
func constantSpec(format string) fmtSpec {
	spec := fmtSpec{length: logic.IntLit(int64(len(format)))}
	verbs := int64(0)
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		verbs++
		sharp, inPrecision, inIndex := false, false, false
		number := int64(0)
		end := func() {
			if inPrecision {
				spec.precision = max(spec.precision, number)
			} else {
				spec.width = max(spec.width, number)
			}
			number = 0
		}
		j := i + 1
	reading:
		for ; j < len(format); j++ {
			c := format[j]
			switch {
			case c == '#':
				sharp = true
			case c == '0' && number == 0 && !inIndex && !inPrecision, c == '+', c == '-', c == ' ':
			case c >= '0' && c <= '9':
				if !inIndex {
					number = min(number*10+int64(c-'0'), fmtMaxWidth)
				}
			case c == '[':
				end()
				inIndex = true
			case c == ']':
				inIndex = false
			case c == '*':
				number = fmtMaxWidth
			case c == '.':
				end()
				inPrecision = true
			default:
				break reading
			}
		}
		end()
		if j < len(format) {
			verb, size := utf8.DecodeRuneInString(format[j:])
			if strings.ContainsRune("qxX", verb) || (sharp && verb == 'v') {
				spec.expands = true
			}
			j += size - 1
		}
		i = j
	}
	spec.verbs = logic.IntLit(verbs)
	return spec
}

// fmtOpKind says how fmt formats one operand at a call, so fmtBound uses the
// matching size formula without walking fields fmt will never inspect.
type fmtOpKind int

const (
	opPlain     fmtOpKind = iota // plain value walked by printValue (or untyped nil)
	opMethod                     // concrete Error() or String() called by handleMethods (never printValue)
	opType                       // %T only (reflect.TypeOf(arg).String(); complete iff concrete)
	opPtrAddr                    // %p only on ptr/slice/map/chan/func/unsafe.Pointer (0x...; width+prec+24)
	opStar                       // * / .* width or precision only (intFromArg; 0 bytes)
	opError                      // interface error (formatted by Error(); assumed length)
	opDirectPtr                  // non-struct pointer printed by fmtPointer (never dereferenced; pad+80)
)

// fmtOperand is a value that is formatted, with its type. For a pointer that
// printValue dereferences (opPlain with pointer set), val and t are what it
// points to. assumed is set for a value whose String or Error method fmt may
// call, whose result has no term. name spells the value, for messages, and
// param says that it is a parameter or a field of one, which a Requires clause
// can name.
type fmtOperand struct {
	kind    fmtOpKind
	val     value
	t       types.Type
	pointer bool
	assumed bool
	name    string
	param   bool
}

// fmtLen is a length the bound counts: of a string or a slice, how many
// bytes each of its units may take, and how it is spelled.
type fmtLen struct {
	length *logic.Term
	coef   int64
	name   string
	param  bool
}

// fmtLinear is a constant and lengths, each with its coefficient.
type fmtLinear struct {
	c    int64
	lens []fmtLen
}

// plus adds two linear forms.
func (l fmtLinear) plus(o fmtLinear) fmtLinear {
	return fmtLinear{c: l.c + o.c, lens: append(slices.Clip(l.lens), o.lens...)}
}

// term is the linear form as a term.
func (l fmtLinear) term() *logic.Term {
	terms := []*logic.Term{logic.IntLit(l.c)}
	for _, n := range l.lens {
		terms = append(terms, logic.Mul(n.length, logic.IntLit(n.coef)))
	}
	return sumOf(terms)
}

// fmtSize is a bound on what fmt writes: fixed, plus the format's own bytes
// and, for each of its verbs, its width, precision, and wrapper, plus each
// operand under the widest verb once for each use, verbs + 1 times, or once
// without a format. complete says that nothing of it is assumed.
type fmtSize struct {
	spec     fmtSpec
	each     fmtLinear
	complete bool
	count    int64
}

// fmtBound returns the bound on the bytes that fmt writes when it formats
// the operands under the spec, apart from the parts the logic has no terms
// for.
//
// Each verb formats one operand, or none, so with V verbs no operand is
// formatted more than V times, and once more after the last verb as an
// extra operand. The bound is the format's own bytes, plus for each verb
// its width, its precision, and what wraps it, plus V + 1 times what each
// operand takes under the widest verb the format has. Without a format,
// each operand is formatted once with %v.
func fmtBound(spec fmtSpec, operands []fmtOperand) fmtSize {
	size := fmtSize{spec: spec, complete: true, count: int64(len(operands))}
	for _, op := range operands {
		var weight fmtLinear
		var whole bool
		switch op.kind {
		case opStar:
			// Consumed by '*' or '.*' via intFromArg; width/precision is already in spec.
			weight, whole = fmtLinear{}, true
		case opType:
			// %T prints reflect.TypeOf(arg).String() padded by spec.width.
			if op.t == nil || types.IsInterface(op.t) {
				weight, whole = fmtLinear{c: spec.width + spec.precision + fmtTypeName(op.t) + 64}, false
			} else {
				weight, whole = fmtLinear{c: spec.width + fmtTypeName(op.t)}, true
			}
		case opPtrAddr:
			// %p on ptr/slice/map/chan/func/unsafe.Pointer prints "0x..." padded by width and precision.
			weight, whole = fmtLinear{c: spec.width + spec.precision + 24}, true
		case opDirectPtr:
			// fmtPointer prints "0x...", "<nil>", "(T)(0x...)", binary bits, or badVerb for a pointer.
			weight, whole = fmtLinear{c: spec.width + spec.precision + fmtTypeName(op.t) + 80}, true
		case opMethod, opError:
			// Concrete String()/Error() or interface error: never walks fields; result length is assumed.
			weight, whole = fmtLinear{c: spec.width + spec.precision + fmtTypeName(op.t) + 64}, false
		default:
			weight, whole = fmtWeight(op.val, op.t, spec, true, op.name)
			for i := range weight.lens {
				weight.lens[i].param = op.param
			}
			if op.pointer {
				// A pointer is printed as & and what it points to, or as
				// <nil>, which takes less.
				weight.c += fmtPointerCost
			}
		}
		size.each = size.each.plus(weight)
		size.complete = size.complete && whole && !op.assumed
	}
	return size
}

// term is the bound as a term.
func (z fmtSize) term() *logic.Term {
	if z.spec.line {
		// A separator or a newline after each operand.
		return logic.Add(logic.IntLit(fmtVerbCost+z.count), z.each.term())
	}
	perVerb := logic.IntLit(z.spec.width + z.spec.precision + fmtVerbCost)
	uses := logic.Add(z.spec.verbs, logic.IntLit(1))
	return sumOf([]*logic.Term{logic.IntLit(fmtVerbCost), z.spec.length, logic.Mul(z.spec.verbs, perVerb), logic.Mul(uses, z.each.term())})
}

// fmtFormatHint is the length of a format that is not a constant that a
// message suggests bounding it by.
const fmtFormatHint = 100

// suggest returns a bound N such that the bound is at most room when every
// length it counts is at most N, and a format that is not a constant at
// most fmtFormatHint; or 0 when there is none.
func (z fmtSize) suggest(room int64) int64 {
	verbs, length, uses := int64(0), int64(0), int64(1)
	if !z.spec.line {
		if known := z.spec.verbs.Value(); z.spec.verbs.Op == logic.OpIntLit && known.IsInt64() {
			verbs = known.Int64()
			length = z.spec.length.Value().Int64()
		} else {
			verbs, length = fmtFormatHint, fmtFormatHint
		}
		uses = verbs + 1
	}
	coefs := int64(0)
	for _, n := range z.each.lens {
		coefs += n.coef
	}
	avail := room - fmtVerbCost - z.count - length - verbs*(z.spec.width+z.spec.precision+fmtVerbCost) - uses*z.each.c
	if coefs == 0 || avail <= 0 {
		return 0
	}
	return avail / (uses * coefs)
}

// fmtTypeName bounds how many bytes fmt writes for the name of a type, which
// %T, %#v, and the wrappers of bad verbs and extra operands print: the
// unaliased spelling (matching Go runtime erasure of type aliases) twice over,
// which covers the spaces reflect adds and the quoting of tags.
func fmtTypeName(t types.Type) int64 {
	if t == nil {
		return 16
	}
	var buf strings.Builder
	writeUnaliasedType(&buf, t, false)
	return int64(2*buf.Len() + 16)
}

// writeUnaliasedType writes t with every type alias deeply resolved so the
// resulting length upper-bounds reflect.Type.String() (which erases aliases).
// fullPkg switches named types to full import paths inside generic type
// arguments and unexported anonymous struct fields, matching reflect.
func writeUnaliasedType(buf *strings.Builder, t types.Type, fullPkg bool) {
	switch u := types.Unalias(t).(type) {
	case *types.Basic:
		buf.WriteString(u.Name())
	case *types.Named:
		if pkg := u.Obj().Pkg(); pkg != nil {
			if fullPkg {
				buf.WriteString(pkg.Path())
			} else {
				buf.WriteString(pkg.Name())
			}
			buf.WriteByte('.')
		}
		buf.WriteString(u.Obj().Name())
		if args := u.TypeArgs(); args != nil && args.Len() > 0 {
			buf.WriteByte('[')
			for i := range args.Len() {
				if i > 0 {
					buf.WriteString(", ")
				}
				writeUnaliasedType(buf, args.At(i), true)
			}
			buf.WriteByte(']')
		}
	case *types.Pointer:
		buf.WriteByte('*')
		writeUnaliasedType(buf, u.Elem(), fullPkg)
	case *types.Slice:
		buf.WriteString("[]")
		writeUnaliasedType(buf, u.Elem(), fullPkg)
	case *types.Array:
		fmt.Fprintf(buf, "[%d]", u.Len())
		writeUnaliasedType(buf, u.Elem(), fullPkg)
	case *types.Map:
		buf.WriteString("map[")
		writeUnaliasedType(buf, u.Key(), fullPkg)
		buf.WriteByte(']')
		writeUnaliasedType(buf, u.Elem(), fullPkg)
	case *types.Chan:
		switch u.Dir() {
		case types.SendOnly:
			buf.WriteString("chan<- ")
		case types.RecvOnly:
			buf.WriteString("<-chan ")
		default:
			buf.WriteString("chan ")
		}
		writeUnaliasedType(buf, u.Elem(), fullPkg)
	case *types.Struct:
		buf.WriteString("struct { ")
		for i := range u.NumFields() {
			if i > 0 {
				buf.WriteString("; ")
			}
			f := u.Field(i)
			if !f.Embedded() {
				if !f.Exported() && f.Pkg() != nil {
					buf.WriteString(f.Pkg().Path())
					buf.WriteByte('.')
				}
				buf.WriteString(f.Name())
				buf.WriteByte(' ')
			}
			writeUnaliasedType(buf, f.Type(), fullPkg)
			if tag := u.Tag(i); tag != "" {
				buf.WriteByte(' ')
				buf.WriteString(strconv.Quote(tag))
			}
		}
		buf.WriteString(" }")
	case *types.Signature:
		buf.WriteString("func")
		writeUnaliasedSigBody(buf, u, fullPkg)
	case *types.Interface:
		buf.WriteString("interface { ")
		first := true
		for i := range u.NumExplicitMethods() {
			if !first {
				buf.WriteString("; ")
			}
			first = false
			m := u.ExplicitMethod(i)
			buf.WriteString(m.Name())
			if sig, ok := m.Type().(*types.Signature); ok {
				writeUnaliasedSigBody(buf, sig, fullPkg)
			}
		}
		for i := range u.NumEmbeddeds() {
			if !first {
				buf.WriteString("; ")
			}
			first = false
			writeUnaliasedType(buf, u.EmbeddedType(i), fullPkg)
		}
		buf.WriteString(" }")
	case *types.TypeParam:
		buf.WriteString(u.Obj().Name())
	default:
		buf.WriteString(types.TypeString(u, func(p *types.Package) string { return p.Path() }))
	}
}

func writeUnaliasedSigBody(buf *strings.Builder, sig *types.Signature, fullPkg bool) {
	buf.WriteByte('(')
	params := sig.Params()
	for i := range params.Len() {
		if i > 0 {
			buf.WriteString(", ")
		}
		pt := params.At(i).Type()
		if sig.Variadic() && i == params.Len()-1 {
			buf.WriteString("...")
			if sl, ok := types.Unalias(pt).(*types.Slice); ok {
				pt = sl.Elem()
			}
		}
		writeUnaliasedType(buf, pt, fullPkg)
	}
	buf.WriteByte(')')
	res := sig.Results()
	if res.Len() == 1 {
		buf.WriteByte(' ')
		writeUnaliasedType(buf, res.At(0).Type(), fullPkg)
	} else if res.Len() > 1 {
		buf.WriteString(" (")
		for i := range res.Len() {
			if i > 0 {
				buf.WriteString(", ")
			}
			writeUnaliasedType(buf, res.At(i).Type(), fullPkg)
		}
		buf.WriteByte(')')
	}
}

// fmtWeight bounds what fmt writes for one value of a type under the widest
// verb of the spec, and says whether it counts all of it. top is set for an
// operand itself, whose elements and fields have terms; below the elements
// of a slice, the lengths of what they hold have none and count as
// nothing. name spells the value.
func fmtWeight(val value, t types.Type, spec fmtSpec, top bool, name string) (fmtLinear, bool) {
	pad := spec.width + spec.precision + fmtTypeName(t)
	perByte := int64(1)
	if spec.expands && !spec.line {
		// % #x writes "0xNN " for each byte, %#v of a []byte "0xNN, ", and
		// %q at most \xNN or \u00NN for each byte it quotes.
		perByte = 6
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsString != 0:
			if !top {
				return fmtLinear{c: pad + 2}, false
			}
			return fmtLinear{c: pad + 2, lens: []fmtLen{{length: logic.Len(val[0]), coef: perByte, name: name}}}, true
		case u.Info()&types.IsComplex != 0:
			// Each part takes the width and the precision, and %f of
			// MaxFloat64 is 317 bytes.
			return fmtLinear{c: 2*(spec.width+spec.precision+330) + fmtTypeName(t) + 4}, true
		case u.Info()&types.IsFloat != 0:
			return fmtLinear{c: pad + 330}, true
		}
		// %#b of MinInt64 is 67 bytes, and nil prints as <nil>.
		return fmtLinear{c: pad + 80}, true
	case *types.Slice:
		elem := u.Elem()
		if !top {
			return fmtLinear{c: pad + 4}, false
		}
		// Each element takes the width and the precision, as %5v of a
		// []int shows, and a separator. A byte slice written as a string
		// takes less for each byte than that, at most six with %#v. What an
		// element takes is a constant: below the top nothing has a term.
		weight, whole := fmtWeight(nil, elem, spec, false, "")
		return fmtLinear{c: pad + 4, lens: []fmtLen{{length: val[2], coef: weight.c + 2, name: name}}}, whole
	case *types.Struct:
		total := fmtLinear{c: pad + 4}
		complete := true
		for i := range u.NumFields() {
			field := u.Field(i)
			total.c += int64(len(field.Name()) + 2)
			lo, hi, _ := fieldLeaves(t, i)
			var leaves value
			if top {
				leaves = val[lo:hi]
			}
			weight, whole := fmtWeight(leaves, field.Type(), spec, top, name+"."+field.Name())
			total = total.plus(weight)
			complete = complete && whole
		}
		return total, complete
	case *types.Pointer:
		// An embedded pointer at depth > 0 printed via fmtPointer (never dereferenced).
		return fmtLinear{c: pad + 80}, true
	}
	// An error, whose text has no term, and anything else that may be
	// formatted holds what is assumed; around it come the width, the
	// precision, and a name.
	return fmtLinear{c: pad + 64}, false
}

// sumOf adds up terms, of which there is at least one.
func sumOf(terms []*logic.Term) *logic.Term {
	total := terms[0]
	for _, t := range terms[1:] {
		total = logic.Add(total, t)
	}
	return total
}
