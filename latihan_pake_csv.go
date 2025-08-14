package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// Struct siswa
type Siswa struct {
	Nama   string
	Nilai  int
	Status string
}

func main() {
	// 1. Baca file CSV
	file, err := os.Open("latihan_input.csv")
	if err != nil {
		fmt.Println("⚠ Gagal membuka file:", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("⚠ Gagal membaca file:", err)
		return
	}

	var daftarSiswa []Siswa

	// 2. Proses data
	for i := 1; i < len(records); i++ {
		nilai, err := strconv.Atoi(records[i][1])
		if err != nil {
			fmt.Println("⚠ Nilai tidak valid untuk", records[i][0])
			continue
		}

		status := "Tidak Lulus"
		if nilai >= 75 {
			status = "Lulus"
		}

		daftarSiswa = append(daftarSiswa, Siswa{
			Nama:   records[i][0],
			Nilai:  nilai,
			Status: status,
		})
	}

	// 3. Buat file CSV baru
	outputFile, err := os.Create("latihan_laporan_print.csv")
	if err != nil {
		fmt.Println("⚠ Gagal membuat file laporan:", err)
		return
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	// Tulis header
	writer.Write([]string{"Nama", "Nilai", "Status"})

	// Tulis data
	for _, siswa := range daftarSiswa {
		writer.Write([]string{
			siswa.Nama,
			strconv.Itoa(siswa.Nilai),
			siswa.Status,
		})
	}

	fmt.Println("✅ Laporan berhasil disimpan ke laporan_siswa.csv")
}
