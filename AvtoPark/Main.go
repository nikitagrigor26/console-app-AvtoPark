package main

import "fmt"

func main() {
	avto := make(map[int]*Avto)
	avto[1] = &Avto{id: 1, name: "Ауди", year: 1990, active: true}
	avto[2] = &Avto{id: 2, name: "Mercdedes-bens", year: 2022, active: false}
	avto[3] = &Avto{id: 3, name: "BMW", year: 2020, active: false}
	answer := true
	for answer == true {
		fmt.Println("Выберите действие которое хотите выполнить:\n 1 : Просмотреть авто\n 2: Добавить авто\n 3 : Отправить в рейс \n 4 : Принять из рейсы\n 5 : Списать авто\n 6: Выйти из программы")
		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 1:
			fmt.Println("Все автомобили")
			viewAvto(avto)
		case 2:
			fmt.Println("Добавление авто")
			var id int
			var name string
			var year int
			var probeg int
			var active bool
			fmt.Print("Введите id авто :")
			fmt.Scan(&id)
			if _, exists := avto[id]; exists {
				fmt.Println("Некоретный ввод, попробуйте снова")
				break
			}
			fmt.Print("Введите марку : ")
			fmt.Scan(&name)
			fmt.Print("Введите пробег : ")
			fmt.Scan(&probeg)
			fmt.Print("Введите год : ")
			fmt.Scan(&year)
			fmt.Print("Введите в аренде ли : ")
			fmt.Scan(&active)
			newAvto := Avto{id: id, name: name, year: year, active: active}
			if err := cheсkCar(&newAvto); err != nil {
				fmt.Println(err)
				break
			}
			if _, exists := avto[id]; exists {
				fmt.Println("такой id есть")
				return
			}
			avto[id] = &newAvto
		case 3:
			fmt.Println("Отправка в рейс")
			var id int
			fmt.Print("Введите id авто которое хотите отправить в рейс")
			fmt.Scan(&id)
			if _, exists := avto[id]; !exists {
				fmt.Println("Такого id не существует")
			} else if avto[id].active {
				fmt.Println("Авто в рейсе")
			} else {
				fmt.Println("авто отправлено в рейс")
				avto[id].active = true
			}
		case 4:
			fmt.Println("Принятие из рейса")
			var id int
			fmt.Print("Введите id авто которое хотит принять")
			fmt.Scan(&id)
			if _, exists := avto[id]; !exists {
				fmt.Println("Такого id не существует")
			} else if avto[id].active == false {
				fmt.Println("Авто не в рейсе")
			} else {
				fmt.Println("авто принято")
				avto[id].active = false
			}
		case 5:
			fmt.Println("Списание авто")
			var id int
			fmt.Print("Введите id авто которое хотите списать")
			fmt.Scan(&id)
			if _, exists := avto[id]; !exists {
				fmt.Println("Такого id не существует")
			} else {
				fmt.Println("авто списано")
				delete(avto, id)
			}
		case 6:
			answer = false
		}
	}
	fmt.Println(avto)
}
