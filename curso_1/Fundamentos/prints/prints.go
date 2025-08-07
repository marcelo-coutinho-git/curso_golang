package main

import "fmt"

func main() {
	fmt.Print("Mesma ")
	fmt.Print("Linha. ")
	//a funcao Print, imprime tudo na mesma linha, mesmo tendo mais de uma sentença de codigo
	fmt.Println("Nova")
	fmt.Println("Linha !")
	//Println faz a quebra de linha quando ha mais de uma instrucao de codigo

	x := 3.141516
	xs := fmt.Sprint(x) //fmt.Sprint, transforma o valor de x (float64) em String
	fmt.Println("O valor de x é " + xs)

	fmt.Printf("O valor de x é %.2f", x) //Printf, é um Print que aceita formataçao

}
