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
	soma := 0
	for i := 0; i < 10; i++ {
		if i == 3 {
			continue
		}
		if i == 8 {
			break
		}
		soma = soma + i
	}
	fmt.Println(soma)
	externa = 3
	for externa > 0 {
		externa--
	}
	for {
		externa++
		if externa == 4 {
			break
		}
	}
	for i := 0; i < 2; i++ {
		i := "sombra-for"
		fmt.Println(i)
	}
	fmt.Println(externa, fatorial(6), fib(10), par(8), impar(8))
	fmt.Println(soma2(2, 3), escala(1.5, 3.0), repetir("ab", 3))
	contar(5)
	fmt.Println()
}

func fatorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * fatorial(n-1)
}

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func par(n int) bool {
	if n == 0 {
		return true
	}
	return impar(n - 1)
}

func impar(n int) bool {
	if n == 0 {
		return false
	}
	return par(n - 1)
}

func soma2(a, b int) int {
	return a + b
}

func escala(x, k float64) float64 {
	return x * k
}

func repetir(texto string, vezes int) string {
	resultado := ""
	for i := 0; i < vezes; i++ {
		resultado = resultado + texto
	}
	return resultado
}

func contar(limite int) {
	for i := 0; i < limite; i++ {
		if i == 3 {
			return
		}
		fmt.Println("contar", i)
	}
}
