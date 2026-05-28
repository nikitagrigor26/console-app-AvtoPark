package main

import "fmt"

func viewAvto(avto map[int]*Avto) {
	for _, a := range avto {
		fmt.Printf("ID: %d\n", a.id)
		fmt.Printf("Марка: %s\n", a.name)
		fmt.Printf("Год выпуска: %d\n", a.year)
		fmt.Printf("Пробег: %d\n", a.probeg)
		fmt.Printf("Активна ли: %t\n", a.active)
		fmt.Println("----------------")
	}
}
