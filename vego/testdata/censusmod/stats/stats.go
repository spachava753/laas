// Package stats is the example of the census in docs/verification.md.
package stats

import (
	"net"
)

func count(xs []int) int { return len(xs) }

func Mean(xs []int) int {
	if count(xs) == 0 {
		return 0
	}
	total := 0
	for _, x := range xs {
		total += x
	}
	return total / count(xs)
}

func Load(addr string) (net.Addr, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return ln.Addr(), nil
}

func Pump(xs []int) chan int {
	ch := make(chan int)
	go func() {
		for _, x := range xs {
			ch <- x
		}
	}()
	return ch
}
