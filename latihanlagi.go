package main

import "fmt"

func prosesData(start int) {
	data := []int{1, 2, 3, 4, 5, 6}

	for i := start; i < len(data); i++ {
		if data[i] == 4 {
			fmt.Println("Break di angka 4")
			return // keluar dari fungsi
		}
		fmt.Println(data[i])
	}
}

func main() {
	fmt.Println("Panggilan pertama:")
	prosesData(0)

	fmt.Println("\nPanggilan kedua:")
	prosesData(4) // lanjut dari index 4
}
