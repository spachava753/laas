package vego

import (
	"fmt"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// quoteCanon writes s as a quoted string without literal '?', so '?' in a
// canonical signature is always a wildcard type.
func quoteCanon(s string) string {
	return strings.ReplaceAll(strconv.Quote(s), "?", `\x3f`)
}

// canonSig writes a signature in a prefix-free canonical form so that two
// identical signatures are written the same: aliases are removed, basic
// types are written by kind, and named types by package path, name, and
// type arguments. A type parameter (or non-method-set constraint) is
// written as the structural wildcard "?", preserving arity, variadicness,
// and concrete positions; a nil signature is "*".
func canonSig(sig *types.Signature) string {
	if sig == nil {
		return "*"
	}
	var b strings.Builder
	var write func(t types.Type)
	tuple := func(tu *types.Tuple) {
		b.WriteByte('(')
		for i := range tu.Len() {
			if i > 0 {
				b.WriteByte(',')
			}
			write(tu.At(i).Type())
		}
		b.WriteByte(')')
	}
	write = func(t types.Type) {
		t = types.Unalias(t)
		switch u := t.(type) {
		case *types.TypeParam:
			b.WriteByte('?')
		case *types.Basic:
			fmt.Fprintf(&b, "b%d;", u.Kind())
		case *types.Named:
			path := ""
			if u.Obj().Pkg() != nil {
				path = u.Obj().Pkg().Path()
			}
			b.WriteByte('n')
			b.WriteString(quoteCanon(path + "." + u.Obj().Name()))
			switch {
			case u.TypeArgs().Len() > 0:
				b.WriteByte('[')
				for i := range u.TypeArgs().Len() {
					if i > 0 {
						b.WriteByte(',')
					}
					write(u.TypeArgs().At(i))
				}
				b.WriteByte(']')
			case u.TypeParams().Len() > 0:
				b.WriteByte('[')
				for i := range u.TypeParams().Len() {
					if i > 0 {
						b.WriteByte(',')
					}
					b.WriteByte('?')
				}
				b.WriteByte(']')
			default:
				b.WriteByte(';')
			}
		case *types.Pointer:
			b.WriteByte('*')
			write(u.Elem())
		case *types.Slice:
			b.WriteString("[]")
			write(u.Elem())
		case *types.Array:
			fmt.Fprintf(&b, "[%d]", u.Len())
			write(u.Elem())
		case *types.Map:
			b.WriteByte('m')
			write(u.Key())
			write(u.Elem())
		case *types.Chan:
			fmt.Fprintf(&b, "c%d", u.Dir())
			write(u.Elem())
		case *types.Signature:
			if u.Variadic() {
				b.WriteString("f1")
			} else {
				b.WriteString("f0")
			}
			tuple(u.Params())
			tuple(u.Results())
		case *types.Struct:
			b.WriteString("s{")
			for i := range u.NumFields() {
				f := u.Field(i)
				name := f.Name()
				if !f.Exported() && f.Pkg() != nil {
					name = f.Pkg().Path() + "." + name
				}
				b.WriteString(quoteCanon(name))
				if f.Embedded() {
					b.WriteByte('1')
				} else {
					b.WriteByte('0')
				}
				b.WriteString(quoteCanon(u.Tag(i)))
				write(f.Type())
			}
			b.WriteByte('}')
		case *types.Interface:
			if !u.IsMethodSet() {
				// A constraint: identity of type sets is not written.
				b.WriteByte('?')
				return
			}
			b.WriteString("i{")
			var ms []*types.Func
			for m := range u.Methods() {
				ms = append(ms, m)
			}
			slices.SortFunc(ms, func(a, b *types.Func) int { return strings.Compare(a.Id(), b.Id()) })
			for _, m := range ms {
				b.WriteString(quoteCanon(m.Id()))
				write(withoutRecv(m.Type().(*types.Signature)))
			}
			b.WriteByte('}')
		default:
			b.WriteByte('?')
		}
	}
	write(withoutRecv(sig))
	return b.String()
}

// sigMeets reports whether two canonical signatures can meet: they are
// equal, either is "*", or they match structurally with "?" matching any
// single type expression on either side.
func sigMeets(a, b string) bool {
	if a == b || a == "*" || b == "*" {
		return true
	}
	if strings.IndexByte(a, '?') < 0 && strings.IndexByte(b, '?') < 0 {
		return false
	}
	ia, ib, ok := matchType(a, 0, b, 0)
	return ok && ia == len(a) && ib == len(b)
}

// skipQuoted skips a double-quoted string starting at s[i] and returns the
// index past the closing quote.
func skipQuoted(s string, i int) (int, bool) {
	if i >= len(s) || s[i] != '"' {
		return 0, false
	}
	for j := i + 1; j < len(s); j++ {
		if s[j] == '\\' {
			j++
			continue
		}
		if s[j] == '"' {
			return j + 1, true
		}
	}
	return 0, false
}

// skipList skips a comma-separated list of canonical types ending at close.
func skipList(s string, i int, close byte) (int, bool) {
	if i >= len(s) {
		return 0, false
	}
	if s[i] == close {
		return i + 1, true
	}
	for {
		var ok bool
		i, ok = skipType(s, i)
		if !ok || i >= len(s) {
			return 0, false
		}
		if s[i] == ',' {
			i++
			continue
		}
		if s[i] == close {
			return i + 1, true
		}
		return 0, false
	}
}

// skipType advances past one self-delimiting canonical type expression at s[i]
// (?, b<k>;, n"..."[...]/;, *T, [n]T, mKV, c<d>T, f<v>(...)(...), s{...}, or
// i{...}) and returns the index immediately after it.
func skipType(s string, i int) (int, bool) {
	if i >= len(s) {
		return 0, false
	}
	switch s[i] {
	case '?':
		return i + 1, true
	case 'b':
		end := strings.IndexByte(s[i+1:], ';')
		if end < 0 {
			return 0, false
		}
		return i + 1 + end + 1, true
	case 'n':
		j, ok := skipQuoted(s, i+1)
		if !ok || j >= len(s) {
			return 0, false
		}
		if s[j] == ';' {
			return j + 1, true
		}
		if s[j] == '[' {
			return skipList(s, j+1, ']')
		}
		return 0, false
	case '*':
		return skipType(s, i+1)
	case '[':
		end := strings.IndexByte(s[i+1:], ']')
		if end < 0 {
			return 0, false
		}
		return skipType(s, i+1+end+1)
	case 'm':
		j, ok := skipType(s, i+1)
		if !ok {
			return 0, false
		}
		return skipType(s, j)
	case 'c':
		if i+1 >= len(s) {
			return 0, false
		}
		return skipType(s, i+2)
	case 'f':
		if i+2 >= len(s) || s[i+2] != '(' {
			return 0, false
		}
		j, ok := skipList(s, i+3, ')')
		if !ok || j >= len(s) || s[j] != '(' {
			return 0, false
		}
		return skipList(s, j+1, ')')
	case 's':
		if i+1 >= len(s) || s[i+1] != '{' {
			return 0, false
		}
		j := i + 2
		for j < len(s) && s[j] != '}' {
			var ok bool
			j, ok = skipQuoted(s, j)
			if !ok || j >= len(s) {
				return 0, false
			}
			j++ // embedded flag
			j, ok = skipQuoted(s, j)
			if !ok {
				return 0, false
			}
			j, ok = skipType(s, j)
			if !ok {
				return 0, false
			}
		}
		if j >= len(s) {
			return 0, false
		}
		return j + 1, true
	case 'i':
		if i+1 >= len(s) || s[i+1] != '{' {
			return 0, false
		}
		j := i + 2
		for j < len(s) && s[j] != '}' {
			var ok bool
			j, ok = skipQuoted(s, j)
			if !ok {
				return 0, false
			}
			j, ok = skipType(s, j)
			if !ok {
				return 0, false
			}
		}
		if j >= len(s) {
			return 0, false
		}
		return j + 1, true
	}
	return 0, false
}

// matchList matches two comma-separated lists of canonical types in lockstep
// until both reach close, failing on any length or element mismatch.
func matchList(a string, ia int, b string, ib int, close byte) (int, int, bool) {
	if ia >= len(a) || ib >= len(b) {
		return 0, 0, false
	}
	if a[ia] == close || b[ib] == close {
		if a[ia] == close && b[ib] == close {
			return ia + 1, ib + 1, true
		}
		return 0, 0, false
	}
	for {
		var ok bool
		ia, ib, ok = matchType(a, ia, b, ib)
		if !ok || ia >= len(a) || ib >= len(b) {
			return 0, 0, false
		}
		if a[ia] == ',' && b[ib] == ',' {
			ia++
			ib++
			continue
		}
		if a[ia] == close && b[ib] == close {
			return ia + 1, ib + 1, true
		}
		return 0, 0, false
	}
}

// matchType matches one canonical type expression at a[ia] against one at
// b[ib]: a "?" on either side matches any single balanced type on the other,
// and concrete constructors must match tag, metadata, and each child type.
func matchType(a string, ia int, b string, ib int) (int, int, bool) {
	if ia >= len(a) || ib >= len(b) {
		return 0, 0, false
	}
	if a[ia] == '?' {
		ib2, ok := skipType(b, ib)
		return ia + 1, ib2, ok
	}
	if b[ib] == '?' {
		ia2, ok := skipType(a, ia)
		return ia2, ib + 1, ok
	}
	if a[ia] != b[ib] {
		return 0, 0, false
	}
	switch a[ia] {
	case 'b':
		ea, eb := strings.IndexByte(a[ia+1:], ';'), strings.IndexByte(b[ib+1:], ';')
		if ea < 0 || eb < 0 || a[ia:ia+1+ea] != b[ib:ib+1+eb] {
			return 0, 0, false
		}
		return ia + 1 + ea + 1, ib + 1 + eb + 1, true
	case 'n':
		ja, oka := skipQuoted(a, ia+1)
		jb, okb := skipQuoted(b, ib+1)
		if !oka || !okb || a[ia+1:ja] != b[ib+1:jb] || ja >= len(a) || jb >= len(b) || a[ja] != b[jb] {
			return 0, 0, false
		}
		if a[ja] == ';' {
			return ja + 1, jb + 1, true
		}
		if a[ja] == '[' {
			return matchList(a, ja+1, b, jb+1, ']')
		}
		return 0, 0, false
	case '*':
		return matchType(a, ia+1, b, ib+1)
	case '[':
		ea, eb := strings.IndexByte(a[ia+1:], ']'), strings.IndexByte(b[ib+1:], ']')
		if ea < 0 || eb < 0 || a[ia:ia+1+ea] != b[ib:ib+1+eb] {
			return 0, 0, false
		}
		return matchType(a, ia+1+ea+1, b, ib+1+eb+1)
	case 'm':
		ja, jb, ok := matchType(a, ia+1, b, ib+1)
		if !ok {
			return 0, 0, false
		}
		return matchType(a, ja, b, jb)
	case 'c':
		if ia+1 >= len(a) || ib+1 >= len(b) || a[ia+1] != b[ib+1] {
			return 0, 0, false
		}
		return matchType(a, ia+2, b, ib+2)
	case 'f':
		if ia+2 >= len(a) || ib+2 >= len(b) || a[ia+1] != b[ib+1] || a[ia+2] != '(' || b[ib+2] != '(' {
			return 0, 0, false
		}
		ja, jb, ok := matchList(a, ia+3, b, ib+3, ')')
		if !ok || ja >= len(a) || jb >= len(b) || a[ja] != '(' || b[jb] != '(' {
			return 0, 0, false
		}
		return matchList(a, ja+1, b, jb+1, ')')
	case 's':
		if ia+1 >= len(a) || ib+1 >= len(b) || a[ia+1] != '{' || b[ib+1] != '{' {
			return 0, 0, false
		}
		ja, jb := ia+2, ib+2
		for ja < len(a) && jb < len(b) && a[ja] != '}' && b[jb] != '}' {
			na, oka := skipQuoted(a, ja)
			nb, okb := skipQuoted(b, jb)
			if !oka || !okb || a[ja:na] != b[jb:nb] || na >= len(a) || nb >= len(b) || a[na] != b[nb] {
				return 0, 0, false
			}
			ta, oka := skipQuoted(a, na+1)
			tb, okb := skipQuoted(b, nb+1)
			if !oka || !okb || a[na+1:ta] != b[nb+1:tb] {
				return 0, 0, false
			}
			var ok bool
			ja, jb, ok = matchType(a, ta, b, tb)
			if !ok {
				return 0, 0, false
			}
		}
		if ja >= len(a) || jb >= len(b) || a[ja] != '}' || b[jb] != '}' {
			return 0, 0, false
		}
		return ja + 1, jb + 1, true
	case 'i':
		if ia+1 >= len(a) || ib+1 >= len(b) || a[ia+1] != '{' || b[ib+1] != '{' {
			return 0, 0, false
		}
		ja, jb := ia+2, ib+2
		for ja < len(a) && jb < len(b) && a[ja] != '}' && b[jb] != '}' {
			ma, oka := skipQuoted(a, ja)
			mb, okb := skipQuoted(b, jb)
			if !oka || !okb || a[ja:ma] != b[jb:mb] {
				return 0, 0, false
			}
			var ok bool
			ja, jb, ok = matchType(a, ma, b, mb)
			if !ok {
				return 0, 0, false
			}
		}
		if ja >= len(a) || jb >= len(b) || a[ja] != '}' || b[jb] != '}' {
			return 0, 0, false
		}
		return ja + 1, jb + 1, true
	}
	return 0, 0, false
}
