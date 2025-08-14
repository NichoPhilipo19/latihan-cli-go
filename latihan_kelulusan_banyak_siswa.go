package main

import (
	"fmt"
)

// Fungsi untuk cek kelulusan
func cekKelulusan(nilai int) string {
	if nilai >= 75 {
		return "Lulus"
	}
	return "Tidak Lulus"
}

func main() {
	var jumlah int
	fmt.Print("Masukkan jumlah siswa: ")
	fmt.Scanln(&jumlah)

	// Slice untuk data siswa
	namaSiswa := make([]string, jumlah)
	nilaiSiswa := make([]int, jumlah)

	var totalNilai, jumlahLulus, jumlahTidakLulus int

	// Input data dengan validasi
	for i := 0; i < jumlah; i++ {
		fmt.Printf("\nSiswa %d:\n", i+1)
		fmt.Print("  Nama  : ")
		fmt.Scanln(&namaSiswa[i])

		for {
			fmt.Print("  Nilai : ")
			_, err := fmt.Scanln(&nilaiSiswa[i])

			if err != nil || nilaiSiswa[i] < 0 || nilaiSiswa[i] > 100 {
				fmt.Println("⚠ Nilai harus angka antara 0–100. Coba lagi.")
				var dummy string
				fmt.Scanln(&dummy) // buang input yang salah
				continue
			}
			break
		}

		totalNilai += nilaiSiswa[i]
		if cekKelulusan(nilaiSiswa[i]) == "Lulus" {
			jumlahLulus++
		} else {
			jumlahTidakLulus++
		}
	}

	// Tampilkan tabel hasil
	fmt.Println("\nNama\tNilai\tStatus")
	fmt.Println("=========================")
	for i := 0; i < jumlah; i++ {
		status := cekKelulusan(nilaiSiswa[i])
		fmt.Printf("%s\t%d\t%s\n", namaSiswa[i], nilaiSiswa[i], status)
	}

	// Tampilkan statistik
	rataRata := float64(totalNilai) / float64(jumlah)
	fmt.Println("\n📊 Statistik:")
	fmt.Printf("  Total siswa       : %d\n", jumlah)
	fmt.Printf("  Jumlah lulus      : %d\n", jumlahLulus)
	fmt.Printf("  Jumlah tidak lulus: %d\n", jumlahTidakLulus)
	fmt.Printf("  Rata-rata nilai   : %.2f\n", rataRata)
}
