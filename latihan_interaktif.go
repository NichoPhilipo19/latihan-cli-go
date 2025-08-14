package main

import (
	"fmt"
)

func prosesData(data []int, startIndex int, stopAt int) (nextIndex int, lanjut bool) {
	for i := startIndex; i < len(data); i++ {
		if data[i] == stopAt {
			fmt.Println("Break di angka", stopAt)

			var pilihan string
			fmt.Print("Mau lanjut lagi? (y/n): ")
			fmt.Scanln(&pilihan)

			if pilihan == "y" {
				return i + 1, true // lanjut dari angka berikutnya
			}
			return 0, false // selesai
		}
		fmt.Println(data[i])
	}
	return 0, false // selesai kalau data habis
}

func main() {
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	startIndex := 0
	for {
		var stopAt int
		fmt.Print("Loop akan berhenti di angka berapa? ")
		fmt.Scanln(&stopAt)

		nextIndex, lanjut := prosesData(data, startIndex, stopAt)
		if !lanjut {
			fmt.Println("Program selesai.")
			break
		}
		startIndex = nextIndex
	}
}
