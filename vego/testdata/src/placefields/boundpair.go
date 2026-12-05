package placefields

import "io"

// BumpY writes q.Y through an interior pointer (a box, so q is not noted in
// the body) and writes w; in Ensures, q is first noted inside the quantifier
// before ps[i].X is read through []*A (where follow switches reads to
// boundSink after indexing ps[i]; F23 of the review of F42).
//
// @Requires w != nil And q != nil
// @Requires Forall i in [0, |ps|): ps[i] != nil And ps[i].X = 0
// @Modifies w, q
// @Ensures Forall i in [0, |ps|): q.Y' = 1 And ps[i].X' = 0
func BumpY(w io.Writer, q *A, ps []*A) {
	p := &q.Y
	*p = 1
	_, _ = w.Write(nil)
}

// BumpYSlice is the twin with []A, where follow passes the outer sink on
// the element hop.
//
// @Requires w != nil And q != nil
// @Requires Forall i in [0, |ps|): ps[i].X = 0
// @Modifies w, q
// @Ensures Forall i in [0, |ps|): q.Y' = 1 And ps[i].X' = 0
func BumpYSlice(w io.Writer, q *A, ps []A) {
	p := &q.Y
	*p = 1
	_, _ = w.Write(nil)
}

// BumpXWrong writes q.X (the same field ps[i].X reads), so the claim is
// false when q is an element of ps.
//
// @Requires w != nil And q != nil
// @Requires Forall i in [0, |ps|): ps[i] != nil And ps[i].X = 0
// @Modifies w, q
// @Ensures Forall i in [0, |ps|): q.X' = 1 And ps[i].X' = 0
func BumpXWrong(w io.Writer, q *A, ps []*A) {
	p := &q.X
	*p = 1
	_, _ = w.Write(nil)
} // want `vego: postcondition may not hold: Forall i in \[0, \|ps\|\): q\.X' = 1 And ps\[i\]\.X' = 0`
