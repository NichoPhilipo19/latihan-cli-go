package main

import (
	"fmt"
)

func prosesHitung(start int, stopAt int, end int) (nextStart int, lanjut bool) {
	for i := start; i <= end; i++ {
		if i == stopAt {
			fmt.Println("Break di angka", stopAt)

			var pilihan string
			fmt.Print("Mau lanjut lagi? (y/n): ")
			fmt.Scanln(&pilihan)

			if pilihan == "y" {
				return i + 1, true // lanjut dari angka berikutnya
			}
			return 0, false // selesai
		}
		fmt.Println(i)
	}
	return 0, false // selesai kalau sudah mencapai end
}

func main() {
	end := 100
	start := 1

	for {
		var stopAt int
		fmt.Printf("Loop akan berhenti di angka berapa? (1 - %d): ", end)
		fmt.Scanln(&stopAt)

		nextStart, lanjut := prosesHitung(start, stopAt, end)
		if !lanjut {
			fmt.Println("Program selesai.")
			break
		}
		start = nextStart
	}
}
