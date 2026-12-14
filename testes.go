package main

import (
	"errors"
	"fmt"
)

func main() {
	//fmt.Println("Hello dev stephers")

	//var name string
	//name = "joao"
	//name := "joao"
	//age := 9

	//fmt.Println(name)
	//fmt.Println(age)

	//if age > 18 {
	//	fmt.Println("Adult")
	//} else {
	//	fmt.Println("Teen")
	//}

	//sum := 0
	//for i := 0; i <= 10; i++ {
	//	fmt.Println("Valor de i: ", i)
	//	sum += i
	//}
	//fmt.Println(sum)

	// array: tamanho definido
	// slices: sem tamanho definido
	fruits := []string{"banana", "avocado"} //slice

	for _, fruit := range fruits {
		fmt.Println("Fruta", fruit)
	}

	sum, err := sum(1, 2)

	fmt.Println(sum)
	fmt.Println(err)
	fmt.Println(sub(3, 2))
}

func sum(num1, num2 int) (int, error) {
	sum := num1 + num2
	err := errors.New("Erro na soma")
	return sum, err
}

func sub(num1, num2 int) int {
	sub := num1 - num2
	return sub
}
