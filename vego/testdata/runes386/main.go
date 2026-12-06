// Command runes386 exercises string([]rune) and []rune(string) at their
// 32-bit allocation edges and prints "ok" when the conversion returns, or
// "panic:" and the panic value when it panics. TestRunes386 runs it built
// for 386.
package main

import (
	"fmt"
	"os"
	"strconv"
	"unsafe"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: runes386 <to-string|to-runes> <len>")
		os.Exit(2)
	}
	mode := os.Args[1]
	n, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("bad length:", err)
		os.Exit(2)
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic:", r)
		}
	}()
	switch mode {
	case "to-string":
		rs := make([]rune, n)
		for i := range rs {
			rs[i] = 0x1F600 // 4-byte UTF-8 rune
		}
		s := string(rs)
		fmt.Println("ok", len(s))
	case "to-runes":
		b := make([]byte, n)
		for i := range b {
			b[i] = 'a'
		}
		s := unsafe.String(unsafe.SliceData(b), len(b))
		rs := []rune(s)
		fmt.Println("ok", len(rs))
	default:
		fmt.Println("unknown mode:", mode)
		os.Exit(2)
	}
}
