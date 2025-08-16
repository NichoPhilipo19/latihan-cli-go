package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// fmt.Println("Program mulai")

	// // fungsi ini akan ditunda sampai main() selesai
	// for i := 1; i <= 5; i++ {
	// 	defer fmt.Println("Defer loop ke", i)
	// }

	// fmt.Println("Program berjalan...")

	file, err := os.Open("contoh.txt")
	if err != nil {
		fmt.Println("Gagal buka file:", err)
		return
	}

	// 2. Pastikan file ditutup otomatis setelah main selesai
	defer file.Close()

	// 3. Baca file baris demi baris
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println("Isi baris:", scanner.Text())
	}

	// 4. Cek kalau ada error saat scan
	if err := scanner.Err(); err != nil {
		fmt.Println("Error saat membaca file:", err)
	}
}
