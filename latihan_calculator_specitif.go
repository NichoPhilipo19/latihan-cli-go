package main

import (
	"fmt"
)

func main() {
	var a, b float64
	var operator string

	fmt.Print("Masukkan angka pertama: ")
	fmt.Scan(&a)

	fmt.Print("Masukkan operator (+, -, *, /): ")
	fmt.Scan(&operator)

	fmt.Print("Masukkan angka kedua: ")
	fmt.Scan(&b)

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
			fmt.Println("⚠ Tidak bisa bagi 0")
			return
		}
	default:
		fmt.Println("⚠ Operator tidak dikenal")
		return
	}

	// ✅ format hasil pakai specifier
	fmt.Printf("Hasil dari %.2f %s %.2f = %.2f\n", a, operator, b, hasil)
}
