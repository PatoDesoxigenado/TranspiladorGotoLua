package main

import "fmt"

type Aluno struct {
	Nome string
	Nota float64
}

func avaliar(a Aluno) (string, bool) {
	if a.Nota >= 6.0 {
		return a.Nome + " aprovado", true
	}
	return a.Nome + " reprovado", false
}

func main() {
	notas := []int{7, 8, 5}
	soma := 0

	for _, n := range notas {
		if n < 6 {
			continue
		}
		soma = soma + n
	}

	aluno := Aluno{Nome: "Ana", Nota: 7.5}
	msg, ok := avaliar(aluno)
	fmt.Println(msg, ok, soma)
}
