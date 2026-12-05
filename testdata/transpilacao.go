package main

import "fmt"

func main() {
	end := 010
	total := (end+2)*3 - 4 - 1
	ação := "olá " + "\"Lua\""
	wide := (9223372036854775808 * 2) - 18446744073709551615
	max := 9223372036854775807
	var n int = 2.0
	var zero int
	var empty string
	var b bool
	var active bool = true
	var f float64 = .125
	var fzero float64
	var _ float64 = f
	var _ float64 = fzero
	const huge = 9223372036854775808
	const one int = huge - 9223372036854775807
	const greeting = "con" + "st"
	const ready bool = true
	var a int = one
	var c int = 3
	a, c = c, a
	a, a = a+1, a+2
	_, n = n, c+2
	empty = "novo"
	active = ready
	fmt.Println(a, c, n, greeting, ready)
	fmt.Println(ação, total, "", wide, max+1, 0-9223372036854775808, wide+(9223372036854775808-9223372036854775807))
	fmt.Println(n, zero, empty, b, active, false)
	min := -9223372036854775808
	neg := -7
	div := 3
	minusOne := -1
	const minConst int = -9223372036854775808
	const precise = 0.1+0.2 == 0.3
	fmt.Println(neg/div, neg%div, -neg/-div, -neg%-div, neg/-div, neg%-div, min/minusOne, min%minusOne)
	fmt.Println(div/min, div%min, minConst/-1, precise)
	fmt.Println(false && 1/zero == 1, true || 1%zero != 0)
	ratio := 7.0 / 2
	first := "a"
	fmt.Println(ratio >= 3.5, !(ratio > 4), first < "á", first != "aa", +div == 3, active && !b)
	ratio = -ratio/2 + 1
	inf := ratio / 0.0
	nan := fzero / 0.0
	fmt.Println(ratio <= -0.75, inf < ratio, nan != nan, ratio*2 == -1.5)
	var inferred = "inferido"
	u, v := 1, 2
	u, w := v, u
	_, _, copied := u, v, inferred
	fmt.Println(u, v, w, copied+"!")
	fmt.Println(1000000, 1000000.0, 0.0001, 0.00001, ratio, inf, nan, -fzero)
	max++
	min--
	ratio++
	fmt.Println(max, min, ratio)
	max--
	min++
	ratio--
	step := 9007199254740992.0
	step++
	fmt.Println(max, min, ratio, step)
	step--
	fmt.Println(step)
	externa := 100
	if externa < 0 {
		fmt.Println("negativa")
	} else if externa == 100 {
		externa := "sombra-if"
		fmt.Println(externa)
	} else {
		fmt.Println("outra")
	}
	{
		externa := externa + 50
		if externa == 150 {
			var externa bool = true
			fmt.Println(externa)
		} else {
			fmt.Println(false)
		}
		fmt.Println(externa)
	}
	fmt.Println(externa)
	fmt.Println()
}
