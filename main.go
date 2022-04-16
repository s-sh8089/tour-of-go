package main

import (
	"fmt"
	"math/rand"
)

func add(x int, y int) int {
	return x + y
}

func swap(x string, y string) (string, string) {
	return y, x
}

func split(sum int) (x, y int) {
	x = sum / 2
	y = sum + 2
	return
}

func main() {
	// fmt.Println("Hello World.", "at", time.Now())
	// fmt.Println("Number：", rand.Int())
	// fmt.Println("typeof", reflect.TypeOf(rand.Int()))
	// fmt.Println("\n", math.Sqrt(2))
	// fmt.Println("\n", math.Pi)
	var numberX int = rand.Int()
	var numberY int = rand.Int()
	var stringX, stringY string = swap("hello", "world") // -> 暗黙的な変数代入 a, b := swap("hello", "world")
	var numA, numB int = split(90)
	fmt.Println("\n", add(numberX, numberY))
	fmt.Println(stringX, "|", stringY)
	fmt.Println(numA, "|", numB)
}
