package main

import (
	"fmt"
)

func main() {
	var a, b float64
	var operator string

	fmt.Print("Masukkan angka pertama: ")
	fmt.Scanln(&a)

	fmt.Print("Masukkan operator (+, -, *, /): ")
	fmt.Scanln(&operator)

	fmt.Print("Masukkan angka kedua: ")
	fmt.Scanln(&b)

	var hasil float64
	switch operator {
	case "+":
		hasil = a + b
	case "-":
		hasil = a - b
	case "*":
		hasil = a * b
	case "/":
		if b != 0 {
			hasil = a / b
		} else {
			fmt.Println("⚠️ Tidak bisa bagi 0")
			return
		}
	default:
		fmt.Println("⚠️ Operator tidak dikenal")
		return
	}

	fmt.Printf("Hasil: %.2f\n", hasil)
}
