package main

import "fmt"

func main() {
	// Exercise 1
	schooling := 9
	fmt.Println(schooling)
	schooling = 10
	fmt.Println(schooling)
	// Exercise 2
	name := "Vladislav"
	fmt.Println(name)
	name = "Stanislav"
	fmt.Println(name)
	// Exercise 3
	steps := 0
	fmt.Println(steps)
	steps = 2000
	fmt.Print(steps)
	fmt.Println(" Хорошая работа! Вы уже на пути к своей ежедневной цели!")
	// Exercise 4
	var largeNumber int 
	largeNumber = 5250000
	fmt.Println(largeNumber)
	// Exercise 5
	const breakTime = 15
	fmt.Println(breakTime)
	//breakTime = 20 //Это вызовет ошибку, поскольку breakTime константа. ЕЕ нельзя изменить после назначения.
	//fmt.Println(breakTime)
}