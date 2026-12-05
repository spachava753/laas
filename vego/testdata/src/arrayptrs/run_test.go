package arrayptrs

import "testing"

// Each defect's claim is false of a run, or it panics.
func TestDefects(t *testing.T) {
	b := &Block{Word: [4]uint32{0, 0, 1}}
	Wrong(b)
	if b.Word[2] == 1 {
		t.Error("Wrong: the write kept the element")
	}
	s := &Stack{items: []int{5, 0}}
	if s.Stale() == 5 {
		t.Error("Stale: the pointer read the old value")
	}
	for name, f := range map[string]func(){"NilIndex": func() { NilIndex() }, "NilDeref": func() { NilDeref() },
		"NilRangeValues": func() { NilRangeValues() }, "Short": func() { Short([]int{1, 2}) }, "NilRangeWrite": NilRangeWrite} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		}()
	}
	if NilRange() != 4 || NilLen() != 4 {
		t.Error("a nil pointer to an array has no length 4")
	}
	a := &[4]int{5, 0, 0, 0}
	TwoParamsMayAlias(a, a)
	if a[0] == 5 {
		t.Error("TwoParamsMayAlias: writing through aliased a kept b[0]")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("NilRecvValueMethod(nil) did not panic")
			}
		}()
		NilRecvValueMethod(nil)
	}()
	s2 := &Stack{items: []int{9, 0}}
	PassOwnedSliceAsArrPtr(s2)
	if s2.items[0] == 9 {
		t.Error("PassOwnedSliceAsArrPtr: aliased array pointer kept its value")
	}
	bx := &Box{blk: &Block{Word: [4]uint32{9, 0, 0, 0}}}
	PassOwnedStructArrPtr(bx)
	if bx.blk.Word[0] == 9 {
		t.Error("PassOwnedStructArrPtr: aliased block array kept its value")
	}
	bx2 := &Box{blk: &Block{Word: [4]uint32{9, 0, 0, 0}}}
	PassOwnedStructSliceConv(bx2)
	if bx2.blk.Word[0] == 9 {
		t.Error("PassOwnedStructSliceConv: aliased block array slice conv kept its value")
	}
	p0, q0 := SneakyZeroFresh(0), ZeroFresh()
	zeroSink = p0
	zeroSink = q0
	if p0 != q0 {
		t.Error("SneakyZeroFresh(0) and ZeroFresh() did not share zerobase")
	}
}

var zeroSink any
