// Package isolatedq is not verified; its entries claim to be isolated.
package isolatedq

// Box holds a function.
type Box struct{ H func() }

// Hand runs what b holds.
func Hand(b *Box) {
	if b.H != nil {
		b.H()
	}
}

// Plain holds a number.
type Plain struct{ N int }

// Look reads b.
func Look(b *Plain) int { return b.N }

// BoxStr holds a function taking a string, whose signature matches neither
// Check() nor Shown.String() in isolatedg.
type BoxStr struct{ H func(string) }

// HandTwo runs what b holds.
func HandTwo(n int, b *BoxStr) {
	if b.H != nil {
		b.H("")
	}
}
