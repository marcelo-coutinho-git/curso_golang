package main

import (
	"fmt"
	"math"
	"reflect"
)

func main() {
	//numeros inteiros
	//sem sinal (só positivo)..uint8, uint16, uint32, uint64

	fmt.Println(1, 2, 1000)
	fmt.Println("Literal inteiro é", reflect.TypeOf(32000)) //Reflect.TypeOf, tras o tipo da variavel

	var b byte = 255 //byte é um alis para uint8
	fmt.Println("O byte é", reflect.TypeOf(b))
	//com sinal..uint8, uint16, uint32, uint64
	i1 := math.MaxInt64
	fmt.Println("O Valor maximo do int é", i1)
	fmt.Println("O tipo de i1 é", reflect.TypeOf(i1))

	//numeros reais com pontos flutuantes (float32, float64)
	var x = 49.99
	fmt.Println("O tipo de x é", reflect.TypeOf(x))

	// boolean

	bo := true
	fmt.Println("O tipo de bo é", reflect.TypeOf(bo))
	fmt.Println(!bo)

	// string
	s1 := "Hello World"
	fmt.Println("O tipo de s1 é", reflect.TypeOf(s1))
	fmt.Println(s1)

	// String com multiplas linhas
	s2 := `Hello
	World`
	fmt.Println(s2)
	fmt.Println("O tamanho de s2 é", len(s2))

	

}
