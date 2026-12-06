package vego

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spachava753/laas/vego/internal/logic"
	"github.com/spachava753/laas/vego/internal/solver"
)

// runeToStrEdge386 is the longest []rune whose worst-case UTF-8 byte length
// plus 3 (runtime.slicerunetostring's size1 + 3) fits in int32 on 386:
// 4 * 536870911 + 3 = 2147483647 == MaxInt32. One more rune wraps size1 + 3
// negative and panics inside slicerunetostring.
const runeToStrEdge386 = 536870911

// strToRuneEdge386 is the longest string whose 4*|s| + sizesSlack fits in
// MaxAlloc (2^32 - 1) on 386: (4294967295 - 65536) / 4 = 1073725439.
const strToRuneEdge386 = (1<<32 - 1 - sizesSlack) / 4

// TestStringRuneEdges evaluates the verifier's exact 32-bit allocation
// bounds for string([]rune) and []rune(string) on each side of their edges.
func TestStringRuneEdges(t *testing.T) {
	parallel(t)
	pv, _ := shippedVerifier(t)
	narrow := narrowVerifier(pv)
	v := &fnVerifier{pkgVerifier: narrow}
	proves := func(goal *logic.Term) bool {
		return narrow.solver().Prove(nil, goal, solver.Options{}) == solver.Proved
	}
	toStrHolds := func(n int64) bool {
		return proves(v.runeConvBound(true, logic.IntLit(n)))
	}
	if !toStrHolds(runeToStrEdge386) || toStrHolds(runeToStrEdge386+1) {
		t.Errorf("string([]rune) bound on 386: holds(%d)=%v holds(%d)=%v",
			runeToStrEdge386, toStrHolds(runeToStrEdge386), runeToStrEdge386+1, toStrHolds(runeToStrEdge386+1))
	}
	toRunesHolds := func(n int64) bool {
		return proves(v.runeConvBound(false, logic.IntLit(n)))
	}
	if !toRunesHolds(strToRuneEdge386) || toRunesHolds(strToRuneEdge386+1) {
		t.Errorf("[]rune(string) bound on 386: holds(%d)=%v holds(%d)=%v",
			strToRuneEdge386, toRunesHolds(strToRuneEdge386), strToRuneEdge386+1, toRunesHolds(strToRuneEdge386+1))
	}
}

// TestRunes386 runs string([]rune) and []rune(string) built for 386 at their
// 32-bit edges: string([]rune) at runeToStrEdge386+1 wraps size1 + 3 negative
// and aborts inside runtime.rawstringtmp with "slice bounds out of range",
// while at the edge (and for []rune(string) at strToRuneEdge386) it passes
// the runtime bounds checks (it may die for want of memory, which is no panic
// or bounds error).
func TestRunes386(t *testing.T) {
	if os.Getenv("VEGO_386") != "1" {
		t.Skip("set VEGO_386=1 to run string([]rune) and []rune(string) at their 32-bit edges; it needs about 3 GB and systemd-run")
	}
	helper := filepath.Join(t.TempDir(), "runes386")
	build := exec.Command("go", "build", "-o", helper, "./testdata/runes386")
	build.Env = append(os.Environ(), "GOARCH=386")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the helper: %v\n%s", err, out)
	}
	run := func(mode string, n int) string {
		cmd := exec.Command("systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=4G", "-p", "MemorySwapMax=0", "--",
			"timeout", "300", helper, mode, strconv.Itoa(n))
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	if out := run("to-string", runeToStrEdge386+1); !strings.Contains(out, "slice bounds out of range") {
		t.Errorf("string([]rune) of %d 4-byte runes on 386 did not hit slice bounds out of range:\n%.2000s", runeToStrEdge386+1, out)
	}
	if out := run("to-string", runeToStrEdge386); strings.Contains(out, "panic:") || strings.Contains(out, "slice bounds out of range") {
		t.Errorf("string([]rune) of %d runes on 386 failed bounds:\n%.2000s", runeToStrEdge386, out)
	} else {
		t.Logf("to-string %d: %.200s", runeToStrEdge386, strings.TrimSpace(out))
	}
	if out := run("to-runes", strToRuneEdge386); strings.Contains(out, "panic:") || strings.Contains(out, "slice bounds out of range") {
		t.Errorf("[]rune(string) of %d bytes on 386 failed bounds:\n%.2000s", strToRuneEdge386, out)
	} else {
		t.Logf("to-runes %d: %.200s", strToRuneEdge386, strings.TrimSpace(out))
	}
}
