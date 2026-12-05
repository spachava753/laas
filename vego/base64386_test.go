package vego

import (
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spachava753/laas/vego/internal/logic"
)

// base64Edge386 is the longest src whose StdEncoding.EncodeToString does not
// wrap int in EncodedLen on a 32-bit target: (n+2)/3*4 wraps past MaxInt32
// (2147483647) at n = 1610612734, where make panics with "len out of range".
const base64Edge386 = 1610612733

// TestNarrowBase64Edge evaluates the requires of the shipped entries of
// encoding/base64 with the sizes of a 32-bit target at their exact edges.
func TestNarrowBase64Edge(t *testing.T) {
	parallel(t)
	pv, imports := shippedVerifier(t)
	narrow := narrowVerifier(pv)
	pkg, err := imports.Import("encoding/base64")
	if err != nil {
		t.Fatal(err)
	}
	{
		fn := contractOfKey(t, narrow, pkg, "(*encoding/base64.Encoding).EncodedLen")
		holds := func(n int) bool {
			check := &sequenceCheck{t: t, pv: narrow, fn: fn, given: map[*types.Var]*logic.Term{
				fn.params[0]: reference(false),
				fn.params[1]: logic.IntLit(int64(n)),
			}}
			return check.holds(fn.requires)
		}
		if holds(-1) || !holds(0) || !holds(base64Edge386) || holds(base64Edge386+1) {
			t.Errorf("EncodedLen on 386: holds(-1)=%v holds(0)=%v holds(%d)=%v holds(%d)=%v",
				holds(-1), holds(0), base64Edge386, holds(base64Edge386), base64Edge386+1, holds(base64Edge386+1))
		}
	}
	{
		fn := contractOfKey(t, narrow, pkg, "(*encoding/base64.Encoding).DecodedLen")
		holds := func(n int) bool {
			check := &sequenceCheck{t: t, pv: narrow, fn: fn, given: map[*types.Var]*logic.Term{
				fn.params[0]: reference(false),
				fn.params[1]: logic.IntLit(int64(n)),
			}}
			return check.holds(fn.requires)
		}
		if holds(-1) || !holds(0) {
			t.Errorf("DecodedLen on 386: holds(-1)=%v holds(0)=%v", holds(-1), holds(0))
		}
	}
	{
		fn := contractOfKey(t, narrow, pkg, "(*encoding/base64.Encoding).EncodeToString")
		holds := func(length int) bool {
			check := &sequenceCheck{t: t, pv: narrow, fn: fn, given: map[*types.Var]*logic.Term{
				fn.params[0]: reference(false),
				fn.params[1]: lengthTerm(length),
			}}
			return check.holds(fn.requires)
		}
		if !holds(base64Edge386) || holds(base64Edge386+1) {
			t.Errorf("EncodeToString on 386: holds(%d)=%v holds(%d)=%v",
				base64Edge386, holds(base64Edge386), base64Edge386+1, holds(base64Edge386+1))
		}
	}
}

// TestBase64386 runs base64.StdEncoding.EncodeToString built for 386 on each
// side of the edge of its requires: one byte more panics before it allocates,
// and the edge itself passes the make of the result.
func TestBase64386(t *testing.T) {
	if os.Getenv("VEGO_386") != "1" {
		t.Skip("set VEGO_386=1 to run base64.EncodeToString at the 32-bit edge of its entry; it needs about 3 GB and systemd-run")
	}
	helper := filepath.Join(t.TempDir(), "base64386")
	build := exec.Command("go", "build", "-o", helper, "./testdata/base64386")
	build.Env = append(os.Environ(), "GOARCH=386")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the helper: %v\n%s", err, out)
	}
	run := func(n int) string {
		cmd := exec.Command("systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=4G", "-p", "MemorySwapMax=0", "--",
			"timeout", "300", helper, strconv.Itoa(n))
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	if out := run(base64Edge386 + 1); !strings.Contains(out, "panic: runtime error: makeslice: len out of range") {
		t.Errorf("base64.StdEncoding.EncodeToString of %d bytes on 386 did not panic in make:\n%.2000s", base64Edge386+1, out)
	}
	if out := run(base64Edge386); strings.Contains(out, "panic:") {
		t.Errorf("base64.StdEncoding.EncodeToString of %d bytes on 386 panicked:\n%.2000s", base64Edge386, out)
	} else {
		t.Logf("%d bytes: %.200s", base64Edge386, strings.TrimSpace(out))
	}
}
