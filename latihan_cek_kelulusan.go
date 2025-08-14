package main

import (
	"fmt"
)

func cekKelulusan(nilai int) (string, string) {
	var grade string

	if nilai >= 85 {
		grade = "A"
	} else if nilai >= 70 {
		grade = "B"
	} else if nilai >= 55 {
		grade = "C"
	} else if nilai >= 40 {
		grade = "D"
	} else {
		grade = "E"
	}

	if nilai >= 55 {
		return "Lulus", grade
	}
	return "Tidak Lulus", grade
}

func main() {
	var nilai int
	fmt.Print("Masukkan nilai ujian: ")

	// Cek apakah input berhasil dibaca
	_, err := fmt.Scanln(&nilai)
	if err != nil {
		fmt.Println("⚠ Input harus berupa angka, bukan huruf.")
		return
	}

	status, grade := cekKelulusan(nilai)
	fmt.Println("Status:", status)
	fmt.Println("Grade :", grade)
}
