package main

import (
	"fmt"
)

// Struct untuk menyimpan data siswa
type Siswa struct {
	Nama  string
	Nilai int
}

// Method untuk cek kelulusan
func (s Siswa) StatusKelulusan() string {
	if s.Nilai >= 75 {
		return "Lulus"
	}
	return "Tidak Lulus"
}

func main() {
	var jumlah int
	fmt.Print("Masukkan jumlah siswa: ")
	fmt.Scanln(&jumlah)

	// Slice of struct untuk menampung semua siswa
	daftarSiswa := make([]Siswa, jumlah)

	var totalNilai, jumlahLulus, jumlahTidakLulus int

	// Input data dengan validasi
	for i := 0; i < jumlah; i++ {
		fmt.Printf("\nSiswa %d:\n", i+1)
		fmt.Print("  Nama  : ")
		fmt.Scanln(&daftarSiswa[i].Nama)

		for {
			fmt.Print("  Nilai : ")
			_, err := fmt.Scanln(&daftarSiswa[i].Nilai)

			if err != nil || daftarSiswa[i].Nilai < 0 || daftarSiswa[i].Nilai > 100 {
				fmt.Println("⚠ Nilai harus angka antara 0–100. Coba lagi.")
				var dummy string
				fmt.Scanln(&dummy) // buang input salah
				continue
			}
			break
		}

		totalNilai += daftarSiswa[i].Nilai
		if daftarSiswa[i].StatusKelulusan() == "Lulus" {
			jumlahLulus++
		} else {
			jumlahTidakLulus++
		}
	}

	// Tampilkan tabel hasil
	fmt.Println("\nNama\tNilai\tStatus")
	fmt.Println("=========================")
	for _, siswa := range daftarSiswa {
		fmt.Printf("%s\t%d\t%s\n", siswa.Nama, siswa.Nilai, siswa.StatusKelulusan())
	}

	// Tampilkan statistik
	rataRata := float64(totalNilai) / float64(jumlah)
	fmt.Println("\n📊 Statistik:")
	fmt.Printf("  Total siswa       : %d\n", jumlah)
	fmt.Printf("  Jumlah lulus      : %d\n", jumlahLulus)
	fmt.Printf("  Jumlah tidak lulus: %d\n", jumlahTidakLulus)
	fmt.Printf("  Rata-rata nilai   : %.2f\n", rataRata)
}
