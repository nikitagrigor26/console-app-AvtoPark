package main

import "errors"

func cheсkCar(avto *Avto) error {
	if avto.name == "" {
		return errors.New("Id не может быть пустым")
	} else if avto.year <= 0 {
		return errors.New("Год не может быть отрицательным")
	} else if avto.probeg < 0 {
		return errors.New("Пробег не может быть отрицательным")
	} else if avto.id <= 0 {
		return errors.New("Id не может быть меньше или равен 0")
	}
	return nil
}
