package stdentries

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

// ItemID returns the wildcard id of the pattern that matched a request.
//
// @Requires r != nil
// @Ensures True
func ItemID(r *http.Request) (id string) {
	return r.PathValue("id")
}

// ItemIDOfAny may be given a nil request.
//
// @Ensures True
func ItemIDOfAny(r *http.Request) (id string) {
	return r.PathValue("id") // want `precondition of PathValue may not hold: r != nil`
}

// ContentType reads a header of a request.
//
// @Requires r != nil
// @Ensures True
func ContentType(r *http.Request) (ct string) {
	return r.Header.Get("Content-Type")
}

// MarkJSON sets a header in hand.
//
// @Requires h != nil
// @Modifies h
// @Ensures True
func MarkJSON(h http.Header) {
	h.Set("Content-Type", "application/json")
}

// MarkQuietly sets a header without saying so.
//
// @Requires h != nil
// @Ensures True
func MarkQuietly(h http.Header) {
	h.Set("Content-Type", "application/json") // want `Set may modify h, which MarkQuietly may not modify`
}

// MarkAny may be given a nil header.
//
// @Modifies h
// @Ensures True
func MarkAny(h http.Header) {
	h.Set("Content-Type", "application/json") // want `precondition of Set may not hold: h != nil`
}

// Router makes a new router.
//
// @Ensures mux != nil
func Router() (mux *http.ServeMux) {
	return http.NewServeMux()
}

// ContextDefaults checks context.Background, context.TODO, and (*http.Request).Context.
//
// @Requires r != nil
// @Ensures ctx != nil
func ContextDefaults(r *http.Request) (ctx context.Context) {
	b := context.Background()
	t := context.TODO()
	_ = b.Err()
	_ = t.Err()
	ctx = r.Context()
	_ = ctx.Err()
	return ctx
}

// RequestContextNil calls Context on a possibly nil *http.Request.
//
// @Ensures True
func RequestContextNil(r *http.Request) (ctx context.Context) {
	return r.Context() // want `precondition of Context may not hold: r != nil`
}

// ParseTwoURLs exercises url.Parse, url.ParseRequestURI, Hostname, and Port
// in both orders.
//
// @Requires |raw1| <= 100 And |raw2| <= 100
// @Ensures True
func ParseTwoURLs(raw1, raw2 string, swap bool) (host string, err error) {
	var u1, u2 *url.URL
	if swap {
		u2, err = url.ParseRequestURI(raw2)
		if err != nil {
			return "", fmt.Errorf("parse2: %w", err)
		}
		u1, err = url.Parse(raw1)
		if err != nil {
			return "", fmt.Errorf("parse1: %w", err)
		}
	} else {
		u1, err = url.Parse(raw1)
		if err != nil {
			return "", fmt.Errorf("parse1: %w", err)
		}
		u2, err = url.ParseRequestURI(raw2)
		if err != nil {
			return "", fmt.Errorf("parse2: %w", err)
		}
	}
	_ = u1.Port()
	_ = u2.Port()
	return u1.Hostname(), nil
}

// URLHostnameNil calls Hostname on a possibly nil *url.URL.
//
// @Ensures True
func URLHostnameNil(u *url.URL) (h string) {
	return u.Hostname() // want `precondition of Hostname may not hold: u != nil`
}

// EscapeRoundTrip exercises QueryEscape, PathEscape, QueryUnescape, and PathUnescape.
//
// @Requires |s| <= 100
// @Ensures |s| = 0 -> err = nil
func EscapeRoundTrip(s string) (out string, err error) {
	qe := url.QueryEscape(s)
	// @Assert |s| <= |qe| And |qe| <= 3 * |s|
	pe := url.PathEscape(s)
	// @Assert |s| <= |pe| And |pe| <= 3 * |s|
	if _, err = url.PathUnescape(pe); err != nil {
		return "", fmt.Errorf("path unescape: %w", err)
	}
	out, err = url.QueryUnescape(qe)
	if err != nil {
		return "", fmt.Errorf("query unescape: %w", err)
	}
	return out, nil
}

// EscapeUnbounded forgets the length bound of QueryEscape.
//
// @Ensures True
func EscapeUnbounded(s string) (out string) {
	return url.QueryEscape(s) // want `precondition of QueryEscape may not hold`
}

// HostPortOps exercises net.SplitHostPort and net.JoinHostPort.
//
// @Requires |hp| <= 100
// @Ensures True
func HostPortOps(hp string) (joined string, err error) {
	h, p, err := net.SplitHostPort(hp)
	if err != nil {
		return "", fmt.Errorf("split: %w", err)
	}
	joined = net.JoinHostPort(h, p)
	return joined, nil
}

// JoinHostPortUnbounded forgets the length bound of JoinHostPort.
//
// @Ensures True
func JoinHostPortUnbounded(h, p string) (out string) {
	return net.JoinHostPort(h, p) // want `precondition of JoinHostPort may not hold`
}
