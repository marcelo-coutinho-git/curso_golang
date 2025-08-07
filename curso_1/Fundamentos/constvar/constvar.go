package main

import (
	"fmt"
	"math"
)

func main() {
	const PI float64 = 3.1415
	var raio = 3.2 // tipo (foat64) inferido pelo compilador

	area := PI * math.Pow(raio, 2) // Forma reduzida de criar variavel
	fmt.Println("A area da circunferencia é de", area)

	const (
		a = 1
		b = 2
	)
	/*
	   Em Go, toda variavel declarada, precisa ser usada, caso contrario, gerara um erro
	*/
	var (
		c = 3
		d = 4
	)
	fmt.Println(a, b, c, d)

	var e, f bool = true, false
	fmt.Println(e, f)

	//é possivel declarar diferentes tipos de variaveis em Go
	g, h, i := 2, false, "teste!"
	fmt.Println(g, h, i)

}
